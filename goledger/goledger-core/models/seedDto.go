package models

type SeedDto struct {
	Books               []Book               `json:"books,omitempty"`
	AccountGroups       []AccountGroup       `json:"account_groups,omitempty"`
	ExtraAccountTypes   []ExtraAccountType   `json:"extra_account_types,omitempty"`
	MetaProperties      []MetaProperties     `json:"meta_properties,omitempty"`
	Accounts            []Account            `json:"accounts,omitempty"`
	ExtraAccounts       []ExtraAccount       `json:"extra_accounts,omitempty"`
	Members             []Member             `json:"members,omitempty"`
	Setting             Setting              `json:"setting,omitempty"`
	Warehouses          []Warehouse          `json:"warehouses,omitempty"`
	ProductUnits        []ProductUnit        `json:"product_units,omitempty"`
	Taxes               []Tax                `json:"taxes,omitempty"`
	InventorySheetTypes []InventorySheetType `json:"inventory_sheet_types"`
	InvoiceConfigs      []InvoiceConfig      `json:"invoice_configs"`
	Roles               []Role               `json:"roles"`
}
