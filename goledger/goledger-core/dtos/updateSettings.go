package dtos

type UpdateSetting struct {
	Id               uint64 `json:"id"`
	TenantId         int64  `json:"tenant_id"`
	BusinessTitle    string `json:"business_title"`
	EconomicCode     string `json:"economic_code" `
	NationalID       string `json:"national_id"`
	RegNumber        string `json:"reg_number"`
	Province         string `json:"province"`
	City             string `json:"city"`
	County           string `json:"county"`
	Address          string `json:"address"`
	PhoneNumber      string `json:"phone_number" `
	PostalCode       string `json:"postal_code"`
	BusinessCurrency string `json:"business_currency"`
}
