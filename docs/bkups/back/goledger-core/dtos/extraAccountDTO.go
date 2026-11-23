package dtos

import (
	"goledger/goledger-core/commons"
	"time"
)

type ExtraAccountDTO struct {
	Name               string        `json:"name"`
	Code               string        `json:"code"`
	Status             string        `json:"status"`
	Timestamp          time.Time     `json:"timestamp"`
	Meta               commons.JSONB `json:"meta"`
	Modified           time.Time     `json:"modified"`
	ExtraAccountTypeId int64         `json:"extra_account_type_id"`
}
