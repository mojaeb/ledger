package dtos

import (
	"time"
)

type RenewTenantPlanDto struct {
	TenantId        uint64     `json:"tenant_id"`
	ExpireDate      *time.Time `json:"expire_date"`
	PlanName        string     `json:"plan_name"`
	PlanId          uint64     `json:"plan_id"`
	MaxJournalLimit int        `json:"max_journal_limit"`
}
