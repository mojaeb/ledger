package dtos

import (
	"goledger/goledger-core/commons"
	"time"
)

type ExtraAccountDTO struct {
	Name                    string        `json:"name"`
	Code                    string        `json:"code"`
	Status                  string        `json:"status"`
	Timestamp               time.Time     `json:"timestamp"`
	Meta                    commons.JSONB `json:"meta"`
	Modified                time.Time     `json:"modified"`
	ExtraAccountTypeId      int64         `json:"extra_account_type_id"`
	PersonGroupID           *uint64       `json:"person_group_id,omitempty"`
	CreditLimit             float64       `json:"credit_limit,omitempty"`
	CreditMode              string        `json:"credit_mode,omitempty"`
	IsBlacklisted           *bool         `json:"is_blacklisted,omitempty"`
	DefaultSalePriceLevelID *uint64       `json:"default_sale_price_level_id,omitempty"`
	DefaultBuyPriceLevelID  *uint64       `json:"default_buy_price_level_id,omitempty"`
	CommissionPercent       float64       `json:"commission_percent,omitempty"`
}
