package validators

import (
	"goledger/goledger-core/models"
)

type SettingValidator struct {
}

func (b *SettingValidator) ValidateSetting(setting *models.Setting) (bool, map[string]int) {
	isValid := true
	message := make(map[string]int, 0)

	if setting.BusinessCurrency == "" {
		isValid = false
		message["BusinessCurrency"] = Required
	}

	return isValid, message
}
