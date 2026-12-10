package commons

import (
	"os"
)

const (
	PaginationDefaultPageSize uint = 25
)

/*
FilteringOperators description:

eq: equal
ne: not equal
gt: greater than
lt: less than
ge: greater or equal than
le: less or equal than
cn: contains
bt: between
*/
var FilteringOperators = []FilteringOperator{"eq", "ne", "gt", "lt", "ge", "le", "cn", "bt"}

func SetEnvTest() {
	os.Setenv("PORT", "8081")
	os.Setenv("DB_ENGINE", "postgres")
	os.Setenv("DB_HOST", "127.0.0.1")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_SSL_MODE", "disable")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("IDENTITY_SERVER", "https://accounts.dariksoft.com")
	os.Setenv("DB_SEED", "false")
	os.Setenv("DB_NAME", "cloudledger")

}

var TrustedPermissions = [][]string{
	{"/v1/accounts", "get"},
	{"/v1/accounts/{id}", "get"},
	{"/v1/accounts/search", "*"},
	{"/v1/accounts/{id}/*", "get"},
	{"/v1/accounts/{id}/extra-account-types", "*"},
	{"/v1/account-groups", "get"},
	{"/v1/account-groups/{id}", "get"},
	{"/v1/account-groups/search", "*"},
	{"/v1/books", "get"},
	{"/v1/books/{id}", "get"},
	{"/v1/books", "post"},
	{"/v1/books/search", "*"},
	{"/v1/extra-accounts", "get"},
	{"/v1/extra-accounts/search", "*"},
	{"/v1/extra-accounts/find-by-type", "get"},
	{"/v1/extra-accounts/{id}", "get"},
	{"/v1/extra-accounts/{id}/*", "get"},
	{"/v1/extra-account-types", "*"},
	{"/v1/extra-account-types/*", "*"},
	{"/v1/dashboard-reports", "*"},
	//{"/v1/payments/search", "*"},
	{"/v1/cheques/{id}", "get"},
	//{"/v1/cheques/search", "*"},
	{"/v1/inventory-sheet-types", "get"},
	{"/v1/inventory-sheet-types/{id}", "get"},
	{"/v1/inventory-sheet-types/search", "post"},
	{"/v1/members/{id}/tenants", "get"},
	{"/v1/policies", "get"},
	{"/v1/policies/role/{role}", "get"},
	{"/v1/person-groups", "get"},
	{"/v1/price-levels", "get"},
	{"/v1/product-categories", "get"},
	{"/v1/product-categories/search", "post"},
	{"/v1/product-categories/{id}/clone-structure", "post"},
	{"/v1/product-categories/{id}", "get"},
	{"/v1/products/{id}", "get"},
	{"/v1/products", "get"},
	{"/v1/products/search", "post"},
	{"/v1/products/bulk-update", "post"},
	{"/v1/products/fast-search", "get"},
	{"/v1/product-units/{id}", "get"},
	{"/v1/product-units", "get"},
	{"/v1/product-units/search", "post"},
	{"/v1/roles/{id}", "get"},
	{"/v1/roles", "get"},
	{"/v1/roles/search", "post"},
	{"/v1/settings", "get"},
	{"/v1/settings/{id}", "get"},
	{"/v1/commons", "get"},
	{"/v1/taxes/{id}", "get"},
	{"/v1/taxes", "get"},
	{"/v1/taxes/search", "post"},
	{"/v1/warehouses/{id}", "get"},
	{"/v1/warehouses", "get"},
	{"/v1/warehouses/search", "post"},
	{"/v1/settings/business", "get"},
	{"/v1/settings/accounts", "get"},
	{"/v1/settings/invoice-forms", "get"},
	{"/v1/settings/invoice-print-templates", "get"},
}
