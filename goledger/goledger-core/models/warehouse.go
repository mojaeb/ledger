package models

import (
	"errors"
	"goledger/goledger-core/error_messages"
	"strings"
)

type Warehouse struct {
	Model
	Name        string `json:"name" gorm:"type:varchar(255)"`
	Description string `json:"description"`
}

func (w *Warehouse) Validate() error {
	if strings.Trim(w.Name, " ") == "" {
		return errors.New(error_messages.WarehouseNameIsEmpty)
	}

	return nil
}
