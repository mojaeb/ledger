package utils

import "fmt"

func GetErrorMessages(errors ...error) string {
	message := ""
	for i := range errors {
		if errors[i] != nil {
			message += fmt.Sprintf("\n %s", errors[i].Error())
		}
	}
	return message
}
