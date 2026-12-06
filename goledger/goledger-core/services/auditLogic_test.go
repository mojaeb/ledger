package services

import (
	"testing"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"goledger/goledger-core/models"
)

func TestAuditDiff(t *testing.T) {
	before := map[string]interface{}{"amount": 1000.0, "person_id": 5.0, "description": "a", "updated_at": "x", "version": 1.0, "gone": "y"}
	after := map[string]interface{}{"amount": 1200.0, "person_id": 5.0, "description": "a", "updated_at": "z", "version": 2.0, "added": true}
	changes := AuditDiff(before, after)
	assert.Equal(t, AuditChange{From: 1000.0, To: 1200.0}, changes["amount"])
	assert.Equal(t, AuditChange{From: "y", To: nil}, changes["gone"], "a removed field is a change")
	assert.Equal(t, AuditChange{From: nil, To: true}, changes["added"])
	assert.NotContains(t, changes, "person_id")
	assert.NotContains(t, changes, "updated_at", "housekeeping fields are ignored")
	assert.NotContains(t, changes, "version")
	assert.Len(t, changes, 3)
	assert.Empty(t, AuditDiff(before, before))
}

func TestAuditDiff_NestedValuesAreComparedAsAWhole(t *testing.T) {
	a := map[string]interface{}{"lines": []interface{}{map[string]interface{}{"qty": 1.0}}}
	b := map[string]interface{}{"lines": []interface{}{map[string]interface{}{"qty": 2.0}}}
	assert.Contains(t, AuditDiff(a, b), "lines")
	assert.Empty(t, AuditDiff(a, map[string]interface{}{"lines": []interface{}{map[string]interface{}{"qty": 1.0}}}))
}

func TestStructToMapAndDiffOfRealStructs(t *testing.T) {
	type doc struct {
		Amount float64 `json:"amount"`
		Memo   string  `json:"memo"`
	}
	before, err := StructToMap(doc{Amount: 10, Memo: "x"})
	assert.NoError(t, err)
	after, err := StructToMap(doc{Amount: 10, Memo: "y"})
	assert.NoError(t, err)
	assert.Equal(t, map[string]AuditChange{"memo": {From: "x", To: "y"}}, AuditDiff(before, after))
}

func TestRedactSensitive(t *testing.T) {
	in := map[string]interface{}{
		"username": "ali", "password": "secret1", "Access_Token": "t",
		"nested": map[string]interface{}{"new_password": "p", "ok": 1.0},
		"list":   []interface{}{map[string]interface{}{"card_number": "6037..."}},
	}
	out := RedactSensitive(in).(map[string]interface{})
	assert.Equal(t, "ali", out["username"])
	assert.Equal(t, "***", out["password"])
	assert.Equal(t, "***", out["Access_Token"])
	assert.Equal(t, 1500.0, RedactSensitive(map[string]interface{}{"shipping_amount": 1500.0}).(map[string]interface{})["shipping_amount"], "a field that merely contains 'pin' is not secret")
	assert.Equal(t, "***", RedactSensitive(map[string]interface{}{"pin": "1234"}).(map[string]interface{})["pin"])
	assert.Equal(t, "***", out["nested"].(map[string]interface{})["new_password"])
	assert.Equal(t, 1.0, out["nested"].(map[string]interface{})["ok"])
	assert.Equal(t, "***", out["list"].([]interface{})[0].(map[string]interface{})["card_number"])
	assert.Equal(t, "secret1", in["password"], "the input is not modified")
}

func TestRedactedJSON(t *testing.T) {
	assert.Equal(t, `{"password":"***","user":"ali"}`, RedactedJSON([]byte(`{"user":"ali","password":"x"}`), 0))
	assert.Equal(t, "", RedactedJSON([]byte("not json"), 0), "unparseable bodies are not stored")
	assert.Equal(t, "", RedactedJSON(nil, 0))
	long := RedactedJSON([]byte(`{"a":"`+string(make([]byte, 0))+`1234567890"}`), 10)
	assert.Equal(t, 10+len("…"), len(long))
}

func TestResourceFromPath(t *testing.T) {
	assert.Equal(t, "invoices", ResourceFromPath("/v1/invoices/5"))
	assert.Equal(t, "cheque-books", ResourceFromPath("/V1/Cheque-Books"))
	assert.Equal(t, "", ResourceFromPath("/"))
	assert.Equal(t, "health", ResourceFromPath("/health"))
}

func TestEvaluateInvoiceLimits(t *testing.T) {
	now := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	old := now.AddDate(0, 0, -40)
	limits := map[string]float64{LimitMaxDiscountPercent: 10, LimitMaxInvoiceAmount: 5000000, LimitEditDays: 30}

	assert.NoError(t, EvaluateInvoiceLimits(limits, InvoiceLimitInput{Gross: 1000000, Discount: 100000, Net: 900000, Now: now}), "exactly 10% is allowed")
	assert.ErrorIs(t, EvaluateInvoiceLimits(limits, InvoiceLimitInput{Gross: 1000000, Discount: 100001, Net: 899999, Now: now}), ErrLimitDiscount)
	assert.ErrorIs(t, EvaluateInvoiceLimits(limits, InvoiceLimitInput{Gross: 6000000, Discount: 0, Net: 6000000, Now: now}), ErrLimitAmount)
	assert.ErrorIs(t, EvaluateInvoiceLimits(limits, InvoiceLimitInput{Gross: 100, Net: 100, InvoiceDate: &old, IsUpdate: true, Now: now}), ErrLimitOldInvoice)
	assert.NoError(t, EvaluateInvoiceLimits(limits, InvoiceLimitInput{Gross: 100, Net: 100, InvoiceDate: &old, IsUpdate: false, Now: now}), "creating is not limited by age")
	recent := now.AddDate(0, 0, -30)
	assert.NoError(t, EvaluateInvoiceLimits(limits, InvoiceLimitInput{Gross: 100, Net: 100, InvoiceDate: &recent, IsUpdate: true, Now: now}), "exactly 30 days is allowed")
	// no limits configured: everything is allowed
	assert.NoError(t, EvaluateInvoiceLimits(nil, InvoiceLimitInput{Gross: 1, Discount: 1, Net: 1e12, InvoiceDate: &old, IsUpdate: true, Now: now}))
	assert.NoError(t, EvaluateInvoiceLimits(map[string]float64{LimitMaxDiscountPercent: 0}, InvoiceLimitInput{Gross: 100, Discount: 99, Now: now}), "zero means no limit")
	assert.NoError(t, EvaluateInvoiceLimits(limits, InvoiceLimitInput{Gross: 0, Discount: 50, Net: -50, Now: now}), "no division by a zero gross")
}

func TestInvoiceDraftTotals(t *testing.T) {
	lines := []*models.InvoiceLine{
		{QuantityUnit: 2, UnitPrice: 1000, DiscountAmount: 100},
		{QuantityBigUnit: 1, BigUnitPrice: 5000, QuantityUnit: 0},
		nil,
		{QuantityUnit: 1, UnitPrice: 0.1},
		{QuantityUnit: 1, UnitPrice: 0.2},
	}
	gross, discount, net := InvoiceDraftTotals(lines)
	assert.Equal(t, 7000.3, gross)
	assert.Equal(t, 100.0, discount)
	assert.Equal(t, 6900.3, net)
}

func TestPermissionMatrix(t *testing.T) {
	policies := [][]string{
		{"seller", "1", "/v1/invoices*", "*"},
		{"seller", "1", "/v1/products*", "get"},
		{"seller", "1", "/v1/extra-accounts*", "post"},
	}
	rows := ComputePermissionMatrix([]string{"invoices", "products", "extra-accounts", "journals"}, policies)
	byRes := map[string]map[string]bool{}
	for _, r := range rows {
		byRes[r.Resource] = r.Allowed
	}
	assert.Equal(t, map[string]bool{"view": true, "create": true, "update": true, "delete": true}, byRes["invoices"])
	assert.Equal(t, map[string]bool{"view": true, "create": false, "update": false, "delete": false}, byRes["products"])
	assert.Equal(t, map[string]bool{"view": false, "create": true, "update": false, "delete": false}, byRes["extra-accounts"])
	assert.Equal(t, map[string]bool{"view": false, "create": false, "update": false, "delete": false}, byRes["journals"])
}

func TestPermissionMatrix_SuperAdminPolicyAllowsEverything(t *testing.T) {
	rows := ComputePermissionMatrix([]string{"anything"}, [][]string{{"admin", "1", "/v1/*", "*"}})
	assert.Equal(t, map[string]bool{"view": true, "create": true, "update": true, "delete": true}, rows[0].Allowed)
	assert.False(t, ComputePermissionMatrix([]string{"x"}, [][]string{{"r", "1"}})[0].Allowed["view"], "malformed policies are ignored")
}

func TestResourcesFromRoutes(t *testing.T) {
	got := ResourcesFromRoutes([]string{"/v1/invoices", "/v1/invoices/:id", "/v1/cheques/trust", "/health", "/v1/", "/v1/:x", "/V1/Orders"})
	assert.Equal(t, []string{"invoices", "cheques", "orders"}, got)
}

func TestDefaultRolePolicies(t *testing.T) {
	assert.Nil(t, DefaultRolePolicies("unknown"))
	for _, role := range DefaultRoleNames {
		assert.NotEmpty(t, DefaultRolePolicies(role), role)
	}
	toPolicies := func(role string) [][]string {
		var out [][]string
		for _, p := range DefaultRolePolicies(role) {
			out = append(out, []string{role, "1", p[0], p[1]})
		}
		return out
	}
	seller := ComputePermissionMatrix([]string{"invoices", "journals", "backups", "policies", "period-locks", "products"}, toPolicies("seller"))
	allowed := map[string]map[string]bool{}
	for _, r := range seller {
		allowed[r.Resource] = r.Allowed
	}
	assert.True(t, allowed["invoices"]["create"])
	assert.False(t, allowed["journals"]["view"], "a seller must not see the journals")
	assert.False(t, allowed["backups"]["view"])
	assert.False(t, allowed["policies"]["update"], "no default role may change permissions")
	assert.False(t, allowed["products"]["create"])
	for _, role := range DefaultRoleNames {
		m := ComputePermissionMatrix([]string{"backups", "policies", "members", "roles", "period-locks"}, toPolicies(role))
		for _, r := range m {
			assert.False(t, r.Allowed["create"] || r.Allowed["update"] || r.Allowed["delete"], "%s must not write %s", role, r.Resource)
		}
	}
}

func TestPhaseOneRolePoliciesWithCasbin(t *testing.T) {
	enforcer, err := casbin.NewEnforcer("../../data/casbin/rbac_with_domains_model.conf")
	require.NoError(t, err)
	for _, role := range DefaultRoleNames {
		_, err := enforcer.AddRoleForUserInDomain("user-"+role, role, "1")
		require.NoError(t, err)
		for _, policy := range DefaultRolePolicies(role) {
			_, err := enforcer.AddPolicy(role, "1", policy[0], policy[1])
			require.NoError(t, err)
		}
	}

	for _, check := range []struct {
		role, path, method string
		allowed            bool
	}{
		{"accountant", "/v1/products/42/prices", "put", true},
		{"accountant", "/v1/products/42", "put", false},
		{"accountant", "/v1/opening/summary", "get", true},
		{"accountant", "/v1/opening/finalize", "post", true},
		{"accountant", "/v1/cheque-books/42/issue-leaf", "post", true},
		{"accountant", "/v1/extra-accounts/42/details", "put", true},
		{"accountant", "/v1/person-groups", "post", true},
		{"seller", "/v1/products/42/prices", "get", true},
		{"seller", "/v1/price-levels", "get", true},
		{"seller", "/v1/products/42/prices", "put", false},
		{"seller", "/v1/opening/finalize", "post", false},
		{"storekeeper", "/v1/cheque-books/42/issue-leaf", "post", false},
	} {
		allowed, err := enforcer.Enforce("user-"+check.role, "1", check.path, check.method)
		require.NoError(t, err)
		assert.Equal(t, check.allowed, allowed, "%s %s %s", check.role, check.method, check.path)
	}
	crossTenant, err := enforcer.Enforce("user-accountant", "2", "/v1/opening/finalize", "post")
	require.NoError(t, err)
	assert.False(t, crossTenant)
}

func TestValidLimitKey(t *testing.T) {
	assert.True(t, ValidLimitKey(LimitMaxDiscountPercent))
	assert.True(t, ValidLimitKey(LimitMaxInvoiceAmount))
	assert.True(t, ValidLimitKey(LimitEditDays))
	assert.False(t, ValidLimitKey(""))
	assert.False(t, ValidLimitKey("max_discount_percent; DROP TABLE"))
}
