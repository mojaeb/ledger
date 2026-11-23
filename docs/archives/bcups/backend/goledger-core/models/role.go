package models

import (
	"errors"
	"goledger/goledger-core/error_messages"
	"regexp"
)

type Role struct {
	Model
	Title     string `json:"title" gorm:"type:VARCHAR(255)"`
	Key       string `json:"key" gorm:"type:VARCHAR(255);uniqueIndex"`
	IsDefault bool   `json:"is_default"`
}

func (r *Role) IsValid() error {
	match, err := regexp.MatchString("^[A-Za-z][A-Za-z0-9]*(?:_[A-Za-z0-9]+)*$", r.Key)
	if err != nil {
		return err
	}
	if !match {
		return errors.New(error_messages.RoleKeyIsNotValid)
	}

	return nil
}
