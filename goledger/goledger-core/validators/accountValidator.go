package validators

import (
	"fmt"
	"github.com/jinzhu/gorm"
	"goledger/config"
	"goledger/goledger-core/dtos"
)

type AccountValidator struct {
	db *gorm.DB
}

func (av *AccountValidator) ValidateAccount(account dtos.AccountDTO) (bool, map[string]int, interface{}) {

	message := make(map[string]int)

	isValid := true
	extraData := 0
	if account.Name == "" {
		isValid = false
		message["Key"] = Required
	}
	if account.GroupID == 0 {
		isValid = false
		message["CategoryId"] = Required
	}
	if len(account.Code) == 0 {
		isValid = false
		message["Code"] = Required
	}

	if len(account.Code) != config.AccountCodeLength && account.ParentID != 0 {
		isValid = false
		message["AccountCode"] = LengthError
		extraData = LengthError
	}

	if len(account.Code) != config.RootAccountCodeLength && account.ParentID == 0 {
		isValid = false
		message["RootAccountCode"] = LengthError
		extraData = LengthError
	}

	//if utils.CountDigits(account.Code) == config.AccountCodeLength && account.ParentID == 0 {
	//	isValid = false
	//	message["ParentAccountId"] = Required
	//}

	fmt.Println(account.ParentID)

	return isValid, message, extraData
}
