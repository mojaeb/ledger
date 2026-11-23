package validators

import (
	"goledger/goledger-core/dtos"
)

type ExtraAccountValidator struct {
}

func (av *ExtraAccountValidator) ValidateExtraAccount(account *dtos.ExtraAccountDTO) (bool, map[string]int) {
	isValid := true
	message := make(map[string]int, 0)

	if account.Name == "" {
		isValid = false
		message["Key"] = Required
	}

	/*	if account.Code == "" {
			isValid = false
			message["Code"] = Required
		}
	*/
	if account.Status == "" {
		isValid = false
		message["Status"] = Required
	}

	if account.ExtraAccountTypeId == 0 {
		isValid = false
		message["ExtraAccountTypeId"] = Required
	}
	/*
		if len(account.Code) != config.ExtraAccountsCodeLength {
			isValid = false
			message["ExtraAccountCode"] = LengthError
		}*/
	return isValid, message
}
