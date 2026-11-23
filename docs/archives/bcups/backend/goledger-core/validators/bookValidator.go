package validators

import (
	"goledger/goledger-core/models"
)

type BookValidator struct {
}

func (b *BookValidator) ValidateBook(book *models.Book) (bool, map[string]int) {
	isValid := true
	message := make(map[string]int, 0)

	if book.Name == "" {
		isValid = false
		message["Key"] = Required
	}

	if book.Status == "" {
		isValid = false
		message["Status"] = Required
	}

	if book.StartDate.IsZero() {
		isValid = false
		message["StartDate"] = Required
	}

	if book.EndDate.IsZero() {
		isValid = false
		message["EndDate"] = Required
	}

	if book.StartDate.After(book.EndDate) {
		isValid = false
		message["DateBalanceError"] = DateBalanceError
	}

	return isValid, message
}
