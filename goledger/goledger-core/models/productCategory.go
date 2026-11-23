package models

import (
	"errors"
	"github.com/lib/pq"
	"goledger/goledger-core/error_messages"
	"strings"
)

type ProductCategory struct {
	Model
	Name        string             `json:"name" gorm:"type:varchar(255)"`
	Description string             `json:"description"`
	ParentId    uint64             `json:"parent_id"`
	Parent      *ProductCategory   `json:"parent,omitempty" gorm:"foreignKey:ParentId"`
	Children    []*ProductCategory `json:"children,omitempty" gorm:"foreignkey:ParentId"`
	Products    []*Product         `json:"products,omitempty" gorm:"foreignkey:CategoryId"`
	Ancestors   pq.Int64Array      `json:"ancestors,omitempty" gorm:"type:integer[]" swaggertype:"array,integer"`
	HasChildren bool               `json:"has_children"`
	IsRoot      bool               `json:"is_root"`
}

func (c *ProductCategory) Validate() error {
	if strings.Trim(c.Name, " ") == "" {
		return errors.New(error_messages.ProductCategoryNameIsEmpty)
	}

	return nil
}
