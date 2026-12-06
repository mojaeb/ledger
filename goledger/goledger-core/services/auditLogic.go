package services

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"time"

	"github.com/casbin/casbin/v2/util"
	"github.com/shopspring/decimal"
	"goledger/goledger-core/models"
)

// ---- audit diff -----------------------------------------------------------------------------

// AuditChange is the old and new value of one changed field.
type AuditChange struct {
	From interface{} `json:"from"`
	To   interface{} `json:"to"`
}

// Housekeeping fields never count as a change.
var auditNoiseKeys = map[string]bool{"created_at": true, "updated_at": true, "deleted_at": true, "version": true}

// StructToMap turns any value into a generic JSON map (numbers become float64), so before and after
// snapshots of the same type can be compared field by field.
func StructToMap(v interface{}) (map[string]interface{}, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AuditDiff returns the fields whose value differs between the two snapshots. A field present on only one
// side counts as changed (the missing side is nil). Nested objects and lists are compared as a whole.
func AuditDiff(before, after map[string]interface{}) map[string]AuditChange {
	changes := map[string]AuditChange{}
	for key, b := range before {
		if auditNoiseKeys[key] {
			continue
		}
		if a, ok := after[key]; !ok || !reflect.DeepEqual(b, a) {
			changes[key] = AuditChange{From: b, To: after[key]}
		}
	}
	for key, a := range after {
		if auditNoiseKeys[key] {
			continue
		}
		if _, ok := before[key]; !ok {
			changes[key] = AuditChange{From: nil, To: a}
		}
	}
	return changes
}

var sensitiveKeyParts = []string{"password", "passwd", "token", "secret", "authorization", "card_number", "cvv"}

// keys that are sensitive only when they match exactly (a substring such as "pin" would also hit "shipping")
var sensitiveExactKeys = map[string]bool{"pin": true, "otp": true}

func isSensitiveKey(key string) bool {
	k := strings.ToLower(key)
	if sensitiveExactKeys[k] {
		return true
	}
	for _, part := range sensitiveKeyParts {
		if strings.Contains(k, part) {
			return true
		}
	}
	return false
}

// RedactSensitive replaces the values of password/token/secret-like fields with "***", recursively, so audit
// entries never store credentials. The input is not modified.
func RedactSensitive(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(t))
		for k, val := range t {
			if isSensitiveKey(k) {
				out[k] = "***"
			} else {
				out[k] = RedactSensitive(val)
			}
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(t))
		for i, val := range t {
			out[i] = RedactSensitive(val)
		}
		return out
	}
	return v
}

// RedactedJSON parses a JSON request body, redacts it and returns it as text limited to max bytes.
// Bodies that are not valid JSON are not stored at all (they could be anything, including secrets).
func RedactedJSON(body []byte, max int) string {
	var parsed interface{}
	if len(body) == 0 || json.Unmarshal(body, &parsed) != nil {
		return ""
	}
	out, err := json.Marshal(RedactSensitive(parsed))
	if err != nil {
		return ""
	}
	if max > 0 && len(out) > max {
		return string(out[:max]) + "…"
	}
	return string(out)
}

// ResourceFromPath returns the resource name of an API path: "/v1/invoices/5" -> "invoices".
func ResourceFromPath(path string) string {
	parts := strings.Split(strings.Trim(strings.ToLower(path), "/"), "/")
	if len(parts) >= 2 && parts[0] == "v1" {
		return parts[1]
	}
	if len(parts) >= 1 {
		return parts[0]
	}
	return ""
}

// ---- member limits --------------------------------------------------------------------------

// Limit keys. A value of 0 (or a missing key) means "no limit".
const (
	LimitMaxDiscountPercent = "max_discount_percent" // highest discount, percent of the gross amount
	LimitMaxInvoiceAmount   = "max_invoice_amount"   // highest net invoice amount
	LimitEditDays           = "edit_days_limit"      // invoices older than this many days cannot be edited
)

var (
	ErrLimitDiscount   = errors.New("the discount is above the limit set for your user")
	ErrLimitAmount     = errors.New("the invoice amount is above the limit set for your user")
	ErrLimitOldInvoice = errors.New("editing invoices older than the limit set for your user is not allowed")
)

// InvoiceLimitInput describes the invoice being saved.
type InvoiceLimitInput struct {
	Gross       float64
	Discount    float64
	Net         float64
	InvoiceDate *time.Time // date of the stored invoice when editing
	Now         time.Time
	IsUpdate    bool
}

// InvoiceDraftTotals estimates gross, discount and net before the invoice is calculated, from the lines
// as the client sent them (quantity x price, minus the discount of each line).
func InvoiceDraftTotals(lines []*models.InvoiceLine) (gross, discount, net float64) {
	g, d := decimal.Zero, decimal.Zero
	for _, l := range lines {
		if l == nil {
			continue
		}
		g = g.Add(decimal.NewFromFloat(l.QuantityUnit).Mul(decimal.NewFromFloat(l.UnitPrice)))
		g = g.Add(decimal.NewFromFloat(l.QuantityBigUnit).Mul(decimal.NewFromFloat(l.BigUnitPrice)))
		d = d.Add(decimal.NewFromFloat(l.DiscountAmount))
	}
	return g.InexactFloat64(), d.InexactFloat64(), g.Sub(d).InexactFloat64()
}

// EvaluateInvoiceLimits checks the user's limits. It returns nil when every configured limit is respected.
func EvaluateInvoiceLimits(limits map[string]float64, in InvoiceLimitInput) error {
	if max := limits[LimitMaxDiscountPercent]; max > 0 && in.Gross > 0 {
		percent := decimal.NewFromFloat(in.Discount).Div(decimal.NewFromFloat(in.Gross)).Mul(decimal.NewFromInt(100))
		if percent.GreaterThan(decimal.NewFromFloat(max).Add(decimal.NewFromFloat(0.00001))) {
			return ErrLimitDiscount
		}
	}
	if max := limits[LimitMaxInvoiceAmount]; max > 0 && decimal.NewFromFloat(in.Net).GreaterThan(decimal.NewFromFloat(max)) {
		return ErrLimitAmount
	}
	if days := limits[LimitEditDays]; in.IsUpdate && days > 0 && in.InvoiceDate != nil && float64(DaysLate(*in.InvoiceDate, in.Now)) > days {
		return ErrLimitOldInvoice
	}
	return nil
}

// ---- permission matrix ----------------------------------------------------------------------

// MatrixAction names the four operations of the permission matrix.
const (
	ActionView   = "view"
	ActionCreate = "create"
	ActionUpdate = "update"
	ActionDelete = "delete"
)

var matrixActions = []struct {
	Name, Method, Sample string // Sample is appended to the resource path
}{
	{ActionView, "get", ""},
	{ActionCreate, "post", ""},
	{ActionUpdate, "put", "/1"},
	{ActionDelete, "delete", "/1"},
}

// MatrixRow is the permission of one role on one resource.
type MatrixRow struct {
	Resource string          `json:"resource"`
	Allowed  map[string]bool `json:"allowed"`
}

// policyAllows evaluates policies of the role the same way the Casbin matcher does
// (keyMatch4 or keyMatch on the path, exact or "*" method).
func policyAllows(policies [][]string, path, method string) bool {
	for _, p := range policies {
		if len(p) < 4 {
			continue
		}
		if (util.KeyMatch4(path, p[2]) || util.KeyMatch(path, p[2])) && (p[3] == method || p[3] == "*") {
			return true
		}
	}
	return false
}

// ComputePermissionMatrix shows, for every resource, which of view/create/update/delete the role's policies
// ([role, domain, path, method]) allow. Update and delete are checked on a sample id of the resource path.
func ComputePermissionMatrix(resources []string, policies [][]string) []MatrixRow {
	rows := make([]MatrixRow, 0, len(resources))
	for _, res := range resources {
		row := MatrixRow{Resource: res, Allowed: map[string]bool{}}
		for _, a := range matrixActions {
			row.Allowed[a.Name] = policyAllows(policies, "/v1/"+res+a.Sample, a.Method)
		}
		rows = append(rows, row)
	}
	return rows
}

// ResourcesFromRoutes lists the unique /v1 resources of registered route paths, sorted by first appearance.
func ResourcesFromRoutes(paths []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range paths {
		parts := strings.Split(strings.Trim(strings.ToLower(p), "/"), "/")
		if len(parts) < 2 || parts[0] != "v1" || parts[1] == "" || strings.HasPrefix(parts[1], ":") || seen[parts[1]] {
			continue
		}
		seen[parts[1]] = true
		out = append(out, parts[1])
	}
	return out
}

// DefaultRolePolicies are the starting permissions of the standard roles. Each entry is {path pattern, method}.
// They are additive defaults: applying them never removes or replaces existing policies.
func DefaultRolePolicies(role string) [][]string {
	all := func(resources ...string) [][]string {
		var out [][]string
		for _, r := range resources {
			out = append(out, []string{"/v1/" + r + "*", "*"})
		}
		return out
	}
	view := func(resources ...string) [][]string {
		var out [][]string
		for _, r := range resources {
			out = append(out, []string{"/v1/" + r + "*", "get"})
		}
		return out
	}
	switch role {
	case "accountant":
		p := all("journals", "accounts", "extra-accounts", "extra-account-types", "cheques", "cheque-books", "cheque-print-templates",
			"payments", "payment-allocations", "invoices", "invoice-guards", "orders", "installment-contracts", "installment-items",
			"treasury", "reports", "reconciliation", "transfer-money", "price-levels", "person-groups", "reminders", "notes")
		p = append(p, []string{"/v1/products/{id}/prices", "put"},
			[]string{"/v1/opening/summary", "get"}, []string{"/v1/opening/finalize", "post"})
		return append(p, view("period-locks", "products", "product-categories", "warehouses", "inventory", "inventory-ops")...)
	case "storekeeper":
		p := all("inventory", "inventory-ops", "warehouses", "reminders", "notes")
		return append(p, view("products", "product-categories", "invoices", "orders", "extra-accounts", "reports")...)
	case "seller":
		p := all("invoices", "orders", "invoice-guards", "reminders", "notes")
		p = append(p, []string{"/v1/extra-accounts*", "get"}, []string{"/v1/extra-accounts*", "post"})
		return append(p, view("products", "product-categories", "price-levels", "person-groups", "warehouses", "reports")...)
	}
	return nil
}

// DefaultRoleNames are the roles DefaultRolePolicies knows.
var DefaultRoleNames = []string{"accountant", "storekeeper", "seller"}
