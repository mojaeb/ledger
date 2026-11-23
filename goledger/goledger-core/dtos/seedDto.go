package dtos

import "goledger/goledger-core/models"

type SeedDto struct {
	Books             []models.Book             `json:"books"`
	AccountGroups     []models.AccountGroup     `json:"account_groups"`
	ExtraAccountTypes []models.ExtraAccountType `json:"extra_account_types"`
	MetaProperty      []models.MetaProperties   `json:"meta_property"`
	Accounts          []models.Account          `json:"accounts"`
	ExtraAccounts     []models.ExtraAccount     `json:"extra_accounts"`
	Members           []models.Member           `json:"members"`
	Setting           models.Setting            `json:"setting"`
}
