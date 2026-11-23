package dtos

import (
	"github.com/jinzhu/gorm/dialects/postgres"
	"github.com/lib/pq"
	"goledger/goledger-core/models"
)

type AccountDTO struct {
	models.Model
	Key         string         `json:"key"`
	Name        string         `json:"name"`
	Code        string         `json:"code"`
	Status      string         `json:"status"`
	Meta        postgres.Jsonb `json:"meta"`
	HasChildren bool           `json:"has_children"`
	Type        string         `json:"type"`
	Level       int            `json:"level"`
	IsRoot      bool           `json:"is_root"`
	Nature      string         `json:"nature"`
	Description string         `json:"description"`

	//relations
	Group    *models.AccountGroup `json:"group"`
	GroupID  uint                 `json:"group_id"`
	Journals []models.Journal     `json:"journals"`
	Parent   *models.Account      `json:"parent"`
	ParentID uint64               `json:"parent_id"`

	Ancestors          pq.Int64Array              `json:"ancestors"`
	IsDefault          bool                       `json:"is_default"`
	ExtraAccountsTypes []*models.ExtraAccountType `json:"extra_accounts_types"`
}
