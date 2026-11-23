package validators

import (
	"goledger/goledger-core/models"
)

type TemplateValidator struct {
}

func (t *TemplateValidator) ValidateTemplate(template *models.Template) (bool, map[string]int) {
	isValid := true
	messages := make(map[string]int)

	if template.Name == "" {
		isValid = false
		messages["Name"] = Required
	}

	if template.Title == "" {
		isValid = false
		messages["Title"] = Required
	}

	//for _, param := range template.Params {
	//	if param.Required && param.Value == "" {
	//		messages[param.Name] = Required
	//		isValid = false
	//	}
	//}

	return isValid, messages
}
