package validators

import (
	"goledger/goledger-core/models"
)

type MemberValidator struct {
}

func (b *MemberValidator) ValidateMember(member *models.Member) (bool, map[string]int) {
	isValid := true
	message := make(map[string]int, 0)

	if member.Username == "" {
		isValid = false
		message["Username"] = Required
	}

	if member.DisplayName == "" {
		isValid = false
		message["DisplayName"] = Required
	}

	return isValid, message
}
