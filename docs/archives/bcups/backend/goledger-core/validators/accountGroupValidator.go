package validators

import (
	"goledger/config"
	"goledger/goledger-core/models"
	"goledger/utils"
)

type accountGroupValidator struct {
}

func NewAccountGroupValidator() *accountGroupValidator {
	return &accountGroupValidator{}
}

func (agv *accountGroupValidator) ValidateAccountGroup(ag *models.AccountGroup) (bool, map[string]int) {
	message := make(map[string]int)
	isValid := true

	if ag.Name == "" {
		isValid = false
		message["Key"] = Required
	}
	if ag.Code == 0 {
		message["Code"] = Required
		isValid = false
	}
	if ag.Type == "" {
		message["Type"] = Required
		isValid = false
	}
	if utils.CountDigits(ag.Code) != config.AccountGroupCodeLength {
		message["AccountGroupCode"] = LengthError
		isValid = false
	}
	return isValid, message
}
