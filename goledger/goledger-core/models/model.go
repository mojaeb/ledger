package models

import (
	"gorm.io/gorm"
	"time"
)

type Model struct {
	TenantId  int64           `json:"tenant_id,omitempty" gorm:"-"`
	ID        uint64          `json:"id" gorm:"type:bigserial"`
	CreatedAt *time.Time      `json:"created_at,omitempty" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt *time.Time      `json:"updated_at,omitempty" gorm:"default:CURRENT_TIMESTAMP"`
	DeletedAt *gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
