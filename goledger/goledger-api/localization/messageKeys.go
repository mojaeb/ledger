package localization

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/utils"
	"strings"
)

/*
* Message keys in languages json files .
* With These keys can fetch messages to any supported language .
 */
const (
	IdKey                                           = "id_key"
	UniqueCode                                      = "_unique_code"
	CodeKey                                         = "code_key"
	NameKey                                         = "name_key"
	UniqueName                                      = "_unique_name"
	BookNotFound                                    = "BookNotFound"
	ReportServerError                               = "ReportServerError"
	StartDateBiggerThanEndDate                      = "StartDateBiggerThanEndDate"
	CantDelete                                      = "CantDelete"
	CantUpdate                                      = "CantUpdate"
	UpdateRootAccountError                          = "UpdateRootAccountError"
	AccountHasTransactionErrorForUpdate             = "AccountHasTransactionErrorForUpdate"
	UpdateDefaultAccountError                       = "UpdateDefaultAccountError"
	CodeIsNotUpdatable                              = "CodeIsNotUpdatable"
	CodeAndNameIsNotUpdatable                       = "CodeAndNameIsNotUpdatable"
	SuccessCreated                                  = "SuccessCreated"
	SuccessUpdated                                  = "SuccessUpdated"
	SuccessDeleted                                  = "SuccessDeleted"
	NotFound                                        = "NotFound"
	BadRequest                                      = "BadRequest"
	DefaultAccountDeleteError                       = "DefaultAccountDeleteError"
	ParentAccountHasChildrenError                   = "ParentAccountHasChildrenError"
	AccountHasTransactionError                      = "AccountHasTransactionError"
	ObjectFound                                     = "ObjectFound"
	ObjectListIsEmpty                               = "ObjectListIsEmpty"
	TenantDuplicated                                = "TenantDuplicated"
	NameEmptyError                                  = "NameEmptyError"
	TemplateNotFound                                = "TemplateNotFound"
	TemplateNotActiveError                          = "TemplateNotActiveError"
	ExtraAccountCodeIsNotUpdateableWithTransactions = "extraAccountCodeIsNotUpdateableWithTransactions"
	DefaultError                                    = 8000
	DuplicatedEntry                                 = 7000
	ValueIsOutOfRange                               = 7001
	IsRequired                                      = 7002
	StringMinLengthError                            = 7003
	UpdateFailed                                    = "UpdateFailed"
	UpdateNotAllowed                                = "UpdateNotAllowed"
	DeleteAutomaticJournalNotAllowed                = "DeleteAutomaticJournalNotAllowed"
	OK                                              = "Ok"
)

type StringsLength int

const (
	StringMinLength StringsLength = 1
	StringMaxLength StringsLength = 30
)
const (
	// govalidator error message for required fields
	NonZeroError = " non zero value required;"
	// govalidator error message for length limited fields .
	StringLengthError = " does not validate as length"
	// this error message belongs to postgresql error
	DuplicatedError              = "pq: duplicate key value violates unique constraint "
	SchemaDuplicatedError        = "ERROR: duplicate key value violates unique constraint "
	transactionsTenantTableError = "transactions_tenant_"
	journalsTenantTableError     = "journals_tenant_"
)

func getErrorInfo(error string) (int, string, []string) {
	errorCode := DefaultError
	propertyName := "8000"

	fieldsList := make([]string, 0)
	if error != "" {

		if strings.Contains(error, NonZeroError) {
			fields := getPropertyFromValidationError(error, NonZeroError)
			for i := range fields {
				fieldsList = append(fieldsList, fields[i])
			}
			errorCode = IsRequired
		}

		if strings.Contains(error, SchemaDuplicatedError) {
			propertyName = parseError(error)
			errorCode = DuplicatedEntry
		}

		if strings.Contains(error, transactionsTenantTableError) {
			propertyName = "Transaction_id"
			errorCode = DuplicatedEntry
		}

		if strings.Contains(error, journalsTenantTableError) {
			propertyName = "Journals_id"
			errorCode = DuplicatedEntry
		}

		if strings.Contains(error, StringLengthError) {
			fields := getPropertyFromValidationError(error, StringLengthError)
			for i := range fields {
				fieldsList = append(fieldsList, fields[i])
			}
			errorCode = StringMinLengthError
		}

		if strings.Contains(error, DuplicatedError) {
			propertyName = getPropertyFromDatabaseError(error, DuplicatedError)
			errorCode = DuplicatedEntry
		}

		if strings.Contains(error, UniqueCode) || strings.Contains(error, CodeKey) {
			propertyName = "code"
			errorCode = DuplicatedEntry
		}

		if strings.Contains(error, NameKey) {
			propertyName = "name"
			errorCode = DuplicatedEntry
		}

		//if strings.Contains(error, IdKey) {
		//	propertyName = "IdKey"
		//	errorCode = DuplicatedEntry
		//}
	}

	return errorCode, propertyName, fieldsList
}

func parseError(msg string) string {
	return strings.Trim(msg, "ERROR")
}

// localize database and golvalidator response to supported languages.
func GetLocalizedDatabaseError(context echo.Context, err error, modelPrefix string) map[string][]string {

	defer func() {
		if r := recover(); r != nil {
			utils.Log("error", r)
			return
		}
	}()

	utils.Log("error", err)

	result := make(map[string][]string)
	errors := make([]string, 0)
	l := NewLocalization()
	canShowBadRequest := true
	if err != nil {
		errorStr := err.Error()
		if strings.Contains(errorStr, "::") {
			delimiter := strings.Index(errorStr, "::")
			key := errorStr[0:delimiter]
			value := errorStr[2+delimiter:]
			msg := l.LoadMessage(context, key)
			msg += " " + l.LoadMessage(context, value)
			errors = append(errors, msg)
			result["response"] = errors
			canShowBadRequest = false
		}

		if strings.Contains(errorStr, "|") {

			k := strings.Split(errorStr, "|")
			msg := l.LoadMessage(context, k[0])

			values := []interface{}{}
			for x := 1; x < len(k); x++ {
				values = append(values, k[x])
			}

			msg = fmt.Sprintf(msg, values...)

			errors = append(errors, msg)
			result["response"] = errors
			canShowBadRequest = false
		}

		code, filedName, fields := getErrorInfo(err.Error())
		errorCode := fmt.Sprintf("%d", code)
		if len(fields) <= 0 && canShowBadRequest {
			filedName = strings.TrimPrefix(filedName, modelPrefix)
			filedName = strings.Title(strings.ToLower(filedName))
			msg := fmt.Sprintf("%s %s", l.LoadMessage(context, filedName), l.LoadMessage(context, errorCode))
			errors = append(errors, msg)
			result["response"] = errors
		} else {
			for i := range fields {
				msg := fmt.Sprintf("%s %s ", l.LoadMessage(context, fields[i]), l.LoadMessage(context, errorCode))
				if errorCode == fmt.Sprintf("%d", StringMinLengthError) {
					msg += fmt.Sprintf("[%d - %d]", StringMinLength, StringMaxLength)
				}
				errors = append(errors, msg)
			}
			result["error"] = errors
		}
	}
	utils.Log("error", result)
	return result
}

/**
* Finds the names of fields from database response
 */
func getPropertyFromDatabaseError(error string, cutest string) string {
	propertyName := strings.Trim(error, cutest)
	propertyName = strings.Trim(propertyName, `"`)
	// _key added by postgres sql error messages to end of column name or model's field name .
	propertyName = strings.TrimSuffix(propertyName, "_key")
	propertyName = strings.TrimSpace(propertyName)

	fmt.Println(propertyName)
	return propertyName
}

/**
* Finds the names of fields from govalidator package response .
 */
func getPropertyFromValidationError(error string, cutest string) []string {
	fieldsList := make([]string, 0)
	// govalidator seperates response messages with semicolon `;`
	sentence := strings.Split(error, ";")
	for index := range sentence {
		i := strings.Index(sentence[index], ":")
		if i != -1 {
			field := sentence[index][0:i]
			if field != "" {
				fieldsList = append(fieldsList, field)
			}
		}
	}

	return fieldsList
}
