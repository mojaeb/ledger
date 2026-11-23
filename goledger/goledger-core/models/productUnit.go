package models

import (
	"errors"
	"goledger/goledger-core/error_messages"
	"strings"
)

type ProductUnit struct {
	Model
	Name        string `json:"name" gorm:"type:varchar(255)"`
	Description string `json:"description"`
	IsDefault   bool   `json:"is_default" gorm:"default:false"`
}

func (p *ProductUnit) Validate() error {
	if strings.Trim(p.Name, " ") == "" {
		return errors.New(error_messages.ProductUnitNameIsEmpty)
	}

	return nil
}
