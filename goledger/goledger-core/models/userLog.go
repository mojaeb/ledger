package models

import (
	"goledger/goledger-core/commons"
)

type UserLog struct {
	Model
	Username    string         `json:"username,omitempty" gorm:"type:varchar(255)"`
	ActionName  string         `json:"action_name,omitempty" gorm:"type:varchar(255)"`
	Description string         `json:"description,omitempty"`
	Payload     *commons.JSONB `json:"payload,omitempty" swaggertype:"object" gorm:"type:jsonb"`
}
