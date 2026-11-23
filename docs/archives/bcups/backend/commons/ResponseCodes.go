package commons

const (
	RESP_CODE_OK                      = 0
	RESP_CODE_UNKNOWN_ERROR           = -1
	RESP_CODE_NOTFOUND                = 1
	RESP_BOOK_NOTFOUND                = 2
	RESP_TEMPLATE_NOTFOUND            = 3
	RESP_TEMPLATE_PARSE_ERROR         = 4
	RESP_EXTRA_ACCOUNT_ALREADY_EXISTS = 5
	RESP_TENANT_ACCESS_DENIED         = 6
	RESP_ACCOUNT_NOTFOUND             = 7
	BOOK_NOT_FOUND                    = "BookNotFound"
)

var responseText = map[int]string{
	RESP_CODE_OK:              "Okay",
	RESP_CODE_UNKNOWN_ERROR:   "Uknown Error occured",
	RESP_CODE_NOTFOUND:        "NOTFOUND",
	RESP_BOOK_NOTFOUND:        "BOOK NOT FOUND",
	RESP_TEMPLATE_NOTFOUND:    "TEMPLATE_NOT_FOUND",
	RESP_TENANT_ACCESS_DENIED: "TenantAccessDenied",
	RESP_ACCOUNT_NOTFOUND:     "Account::NotFoundError",
}

func ResponseText(code int) string {
	return responseText[code]
}
