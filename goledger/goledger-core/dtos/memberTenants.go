package dtos

import "goledger/goledger-core/models"

type MemberTenants struct {
	Tenants []models.Tenant `json:"tenants"`
}
