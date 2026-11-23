package dtos

type AccountBalanceDTO struct {
	Balance       float64 `json:"balance"`
	Value         float64 `json:"value"`
	AccountName   string  `json:"account_name"`
	AccountId     uint64  `json:"account_id"`
	AccountNature string  `json:"account_nature"`
}
