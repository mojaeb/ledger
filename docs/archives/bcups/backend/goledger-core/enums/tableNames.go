package enums

type Table struct {
	AccountGroups                      string
	Accounts                           string
	Books                              string
	ExtraAccountTypes                  string
	ExtraAccountTypesAccountsRelations string
	ExtraAccounts                      string
	Journals                           string
	Members                            string
	MetaProperties                     string
	SeedHistories                      string
	Settings                           string
	TemplateKeys                       string
	TemplateParameters                 string
	Transactions                       string
	Templates                          string
	TenantMembers                      string
	Tenants                            string
	UserLogs                           string
	Warehouses                         string
	Taxes                              string
	ProductUnits                       string
	InventorySheetTypes                string
	InvoiceConfigs                     string
	Roles                              string
}

func NewTables() Table {
	return Table{
		AccountGroups:                      "account_groups",
		Accounts:                           "accounts",
		Books:                              "books",
		ExtraAccountTypes:                  "extra_account_types",
		ExtraAccountTypesAccountsRelations: "extra_account_types_accounts",
		ExtraAccounts:                      "extra_accounts",
		Journals:                           "journals",
		Members:                            "members",
		MetaProperties:                     "meta_properties",
		SeedHistories:                      "seed_histories",
		Settings:                           "settings",
		TemplateKeys:                       "template_keys",
		TemplateParameters:                 "template_parameters",
		Transactions:                       "transactions",
		Templates:                          "templates",
		TenantMembers:                      "tenant_members",
		Tenants:                            "tenants",
		UserLogs:                           "user_logs",
		Warehouses:                         "warehouses",
		Taxes:                              "taxes",
		ProductUnits:                       "product_units",
		InventorySheetTypes:                "inventory_sheet_types",
		InvoiceConfigs:                     "invoice_configs",
		Roles:                              "roles",
	}
}
