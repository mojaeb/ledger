package validators

import (
	"goledger/config"
	"goledger/goledger-core/models"
	"goledger/utils"
)

type ExtraAccountTypeValidator struct {
}

func (av *ExtraAccountTypeValidator) ValidateExtraTypeAccount(extraAccountType *models.ExtraAccountType) (bool, map[string]int) {
	isValid := true
	message := make(map[string]int, 0)

	if extraAccountType.Name == "" {
		isValid = false
		message["Key"] = Required
	}

	if extraAccountType.Code == 0 {
		isValid = false
		message["Code"] = Required
	}

	if extraAccountType.Key == "" {
		isValid = false
		message["Key"] = Required
	}

	if utils.CountDigits(extraAccountType.Code) != config.ExtraAccountTypeCodeLength {
		isValid = false
		message["ExtraAccountTypeCode"] = LengthError
	}

	return isValid, message
}
