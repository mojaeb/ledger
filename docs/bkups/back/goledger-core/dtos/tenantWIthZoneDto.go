package dtos

type TenantWithZone struct {
	TenantId    string `json:"tenantId"`
	TenantName  string `json:"tenantName"`
	ZoneAddress string `json:"zoneAddress"`
}
