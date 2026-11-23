package models

import (
	"crypto/sha256"
	"fmt"
	"gorm.io/gorm"
	"math/rand"
	"time"
)

type Tenant struct {
	ID           uint64     `json:"id,omitempty" gorm:"type: serial"`
	CreatedAt    time.Time  `json:"created_at,omitempty" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time  `json:"updated_at,omitempty" gorm:"default:CURRENT_TIMESTAMP"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty" gorm:"default:null"`
	Name         string     `json:"name,omitempty" gorm:"not null;type:varchar(255)"`
	Description  string     `json:"description,omitempty"`
	Hash         string     `json:"hash,omitempty"`
	BusinessType string     `json:"business_type,omitempty"`
	Setting      *Setting   `json:"setting,omitempty" gorm:"-"`
	TenantId     int64      `json:"tenant_id,omitempty" gorm:"unique"`
	Members      []*Member  `gorm:"many2many:tenant_members;" json:"members"`
	SeedData     SeedDto    `json:"seed_data,omitempty" gorm:"-"`
	Policies     []Policy   `json:"policies" gorm:"-"`
}

func (tenant *Tenant) BeforeCreate(db *gorm.DB) error {
	h := sha256.New()
	salt := make([]byte, 4)
	rand.Read(salt)
	h.Write([]byte(fmt.Sprintf("%d_%x", tenant.TenantId, salt)))
	tenant.Hash = fmt.Sprintf("%x", h.Sum(nil))
	return nil
}

func (tenant *Tenant) BeforeSave(db *gorm.DB) error {
	h := sha256.New()
	salt := make([]byte, 4)
	rand.Read(salt)
	h.Write([]byte(fmt.Sprintf("%d_%x", tenant.TenantId, salt)))
	tenant.Hash = fmt.Sprintf("%x", h.Sum(nil))
	return nil
}

type Policy struct {
	Subject string `json:"sub"`
	Object  string `json:"obj"`
	Domain  string `json:"dom"`
	Action  string `json:"act"`
}
