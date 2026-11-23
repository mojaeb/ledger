package models

type TenantMember struct {
	Model
	TenantId uint64 `json:"tenant_id"`
	MemberId uint64 `json:"member_id"`
	Role     string `json:"role"`
}
