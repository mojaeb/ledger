package services

import (
	"errors"
	"strings"

	"goledger/commons"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"gorm.io/gorm/clause"
)

var ErrOutstandingInvoiceFilter = errors.New("invalid outstanding invoice filter")

type OutstandingInvoiceTotals struct {
	Invoiced float64 `json:"invoiced"`
	Paid     float64 `json:"paid"`
	Balance  float64 `json:"balance"`
}

func (service *InvoiceService) FindOutstanding(tenantID int64, bookID uint64, invoiceType models.InvoiceType, page, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) (commons.ResultSet, OutstandingInvoiceTotals, error) {
	var result commons.ResultSet
	var totals OutstandingInvoiceTotals
	if bookID == 0 || (invoiceType != models.InvoiceTypeSale && invoiceType != models.InvoiceTypePurchase) {
		return result, totals, ErrOutstandingInvoiceFilter
	}

	validColumns := map[string]bool{
		"id": true, "journal_id": true, "date_time": true, "person_id": true, "description": true,
		"discount_amount": true, "tax_amount": true, "amount": true, "payed_amount": true, "is_cleared": true,
	}
	var reportFilters []commons.Filtering
	if filters != nil {
		for _, filter := range *filters {
			// The active book and invoice type are supplied independently of the filter body.
			if filter.FieldName == "book_id" || filter.FieldName == "invoice_type" {
				continue
			}
			if !validColumns[filter.FieldName] || !validOutstandingFilterValue(filter) {
				return result, totals, ErrOutstandingInvoiceFilter
			}
			reportFilters = append(reportFilters, filter)
		}
	}
	orderColumn := "date_time"
	descending := true
	if orderBy != nil && orderBy.FieldName != "" {
		if !validColumns[orderBy.FieldName] || (!strings.EqualFold(orderBy.Sort, "asc") && !strings.EqualFold(orderBy.Sort, "desc")) {
			return result, totals, ErrOutstandingInvoiceFilter
		}
		orderColumn = orderBy.FieldName
		descending = strings.EqualFold(orderBy.Sort, "desc")
	}

	tx := schemaHelper.Start(service.DB, tenantID)
	defer tx.Rollback()
	query := tx.Model(&models.Invoice{}).
		Where("book_id = ? AND invoice_type = ? AND amount > COALESCE(payed_amount, 0)", bookID, invoiceType)
	query = helpers.ParseFiltering(query, &reportFilters, false)
	var aggregate struct {
		Total uint
		OutstandingInvoiceTotals
	}
	if err := query.Select(`COUNT(*) AS total,
		COALESCE(SUM(amount), 0) AS invoiced, COALESCE(SUM(payed_amount), 0) AS paid,
		COALESCE(SUM(amount - COALESCE(payed_amount, 0)), 0) AS balance`).Scan(&aggregate).Error; err != nil {
		return result, totals, err
	}
	totals = aggregate.OutstandingInvoiceTotals
	pagination := (&commons.Pagination{}).Paginate(aggregate.Total, perPage, page)
	invoices := []models.Invoice{}
	err := query.Select("id", "serial", "date_time", "description", "person_id", "amount", "tax_amount", "discount_amount", "invoice_type", "journal_id", "payment_id", "payed_amount").
		Preload("Person").
		Order(clause.OrderByColumn{Column: clause.Column{Name: orderColumn}, Desc: descending}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true}).
		Offset(int(pagination.GetOffset())).Limit(int(pagination.PerPage)).Find(&invoices).Error
	if err != nil {
		return result, totals, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return result, totals, err
	}
	result = commons.ResultSet{Data: &invoices, Pagination: pagination, Filters: filters, OrderBy: orderBy}
	return result, totals, nil
}

func validOutstandingFilterValue(filter commons.Filtering) bool {
	if filter.Operator == "bt" {
		values, ok := filter.Value.([]interface{})
		return ok && len(values) == 2 && validOutstandingScalar(values[0]) && validOutstandingScalar(values[1])
	}
	switch filter.Operator {
	case "eq", "ne", "gt", "lt", "ge", "le", "cn":
		return validOutstandingScalar(filter.Value)
	default:
		return false
	}
}

func validOutstandingScalar(value interface{}) bool {
	switch value.(type) {
	case string, float64, int, uint64, bool:
		return true
	default:
		return false
	}
}
