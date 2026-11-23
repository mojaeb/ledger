package models

import (
	"goledger/goledger-core/commons"
)

type MetaProperties struct {
	Model
	Key                string             `json:"key,omitempty" gorm:"type:VARCHAR(255)"`
	Title              string             `json:"title,omitempty" gorm:"type:VARCHAR(255)"`
	Placeholder        string             `json:"placeholder,omitempty" gorm:"type:VARCHAR(255)"`
	Required           bool               `json:"required" gorm:"default:false"`
	ExtraAccountTypeId uint64             `json:"extra_account_type_id,omitempty"`
	InputType          MetaPropsInputType `json:"input_type" gorm:"type:VARCHAR(255)"`
	Values             commons.JSONArray  `json:"values,omitempty" gorm:"type:jsonb"`
}

type MetaPropsInputType string

const (
	InputTypeString   MetaPropsInputType = "string"
	InputTypeNumber   MetaPropsInputType = "number"
	InputTypeDropdown MetaPropsInputType = "dropdown"
	InputTypeText     MetaPropsInputType = "text"
	InputTypeRadio    MetaPropsInputType = "radio"
	InputTypeDate     MetaPropsInputType = "date"
)
