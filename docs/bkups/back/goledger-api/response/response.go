package response

import (
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/utils"
	"net/http"
	"strings"
)

var (
	localize = localization.NewLocalization()
)

func NewBadRequest(ctx echo.Context, err ...error) error {
	for i := range err {
		if err[i] != nil {
			utils.Log("error", err[i].Error())
		}
	}
	messages := make([]string, 0)
	messages = append(messages, localize.LoadMessage(ctx, localization.BadRequest))
	return ctx.JSON(http.StatusBadRequest,
		commons.ApiResponse{
			Data:         nil,
			Message:      messages,
			ResponseCode: http.StatusBadRequest})
}

func NewBadRequestWithMessage(ctx echo.Context, message string, isLocalize bool, err ...error) error {
	for i := range err {
		if err[i] != nil {
			utils.Log("error", err[i].Error())
		}
	}
	msg := message
	if isLocalize {
		msg = localize.LoadMessage(ctx, message)
	}
	messages := make([]string, 0)
	messages = append(messages, msg)
	return ctx.JSON(http.StatusBadRequest,
		commons.ApiResponse{
			Data:         nil,
			Message:      messages,
			ResponseCode: http.StatusBadRequest})
}

func NewSuccessResponseForCreate(ctx echo.Context, data interface{}) error {
	return ctx.JSON(http.StatusOK,
		commons.ApiResponse{
			Data:         data,
			Message:      localize.LoadMessage(ctx, localization.SuccessCreated),
			ResponseCode: http.StatusOK})
}

func NewSuccessResponseForDelete(ctx echo.Context) error {
	return ctx.JSON(http.StatusOK,
		commons.ApiResponse{
			Data:         nil,
			Message:      localize.LoadMessage(ctx, localization.SuccessDeleted),
			ResponseCode: http.StatusOK})
}

func NewSuccessResponseForUpdate(ctx echo.Context, data ...interface{}) error {
	var result interface{}
	if len(data) > 0 {
		result = data[0]
	}
	return ctx.JSON(http.StatusOK,
		commons.ApiResponse{
			Data:         result,
			Message:      localize.LoadMessage(ctx, localization.SuccessUpdated),
			ResponseCode: http.StatusOK})
}

func NewNotFoundError(ctx echo.Context) error {
	messages := make([]string, 0)
	messages = append(messages, localize.LoadMessage(ctx, localization.NotFound))
	return ctx.JSON(http.StatusNotFound,
		commons.ApiResponse{
			Data:         nil,
			Message:      messages,
			ResponseCode: http.StatusNotFound})
}

func NewNotFoundErrorWithMessage(ctx echo.Context, message string, isLocalize bool) error {
	messages := make([]string, 0)
	if isLocalize {
		message = localize.LoadMessage(ctx, message)
	}
	messages = append(messages, message)
	return ctx.JSON(http.StatusNotFound,
		commons.ApiResponse{
			Data:         nil,
			Message:      messages,
			ResponseCode: http.StatusNotFound})
}

func NewSuccessResponseWithData(ctx echo.Context, data interface{}) error {
	return ctx.JSON(http.StatusOK,
		commons.ApiResponse{
			Data:         data,
			Message:      localize.LoadMessage(ctx, localization.ObjectFound),
			ResponseCode: http.StatusOK})
}

func NewBadRequestWithDatabaseLocalizeError(ctx echo.Context, messageKey string, err error) error {

	return ctx.JSON(http.StatusBadRequest,
		commons.ApiResponse{
			Message:      localization.GetLocalizedDatabaseError(ctx, err, messageKey)["response"],
			ResponseCode: http.StatusBadRequest})

}

func GetErrorsArrayLocalizedResponse(ctx echo.Context, messageKey string, errors []error) error {

	var res []string

	for _, err := range errors {
		msgs := localization.GetLocalizedDatabaseError(ctx, err, messageKey)["response"]
		for _, msg := range msgs {
			res = append(res, msg)
		}
	}

	return ctx.JSON(http.StatusBadRequest,
		commons.ApiResponse{
			Message:      res,
			ResponseCode: http.StatusBadRequest})
}

func NewBadRequestForValidation(ctx echo.Context, message map[string]int) error {
	msg := localize.ParseMessage(ctx, message)

	return ctx.JSON(http.StatusBadRequest,
		commons.ApiResponse{
			Data:         nil,
			Message:      msg,
			ResponseCode: http.StatusBadRequest})
}

func GetLocalizedMessages(ctx echo.Context, status int32, messages ...string) error {
	result := make([]string, 0)

	if len(messages) > 0 {
		for _, message := range messages {
			msg := localize.LoadMessage(ctx, message)
			if strings.Trim(msg, " ") == "" {
				msg = message
			}
			result = append(result, msg)
		}
	}

	return ctx.JSON(int(status),
		commons.ApiResponse{
			Data:         nil,
			Message:      result,
			ResponseCode: status})
}

func NewConflictWithMessage(ctx echo.Context, message string, isLocalize bool, err ...error) error {
	for i := range err {
		if err[i] != nil {
			utils.Log("error", err[i].Error())
		}
	}
	msg := message
	if isLocalize {
		msg = localize.LoadMessage(ctx, message)
	}
	messages := make([]string, 0)
	messages = append(messages, msg)
	return ctx.JSON(http.StatusConflict,
		commons.ApiResponse{
			Data:         nil,
			Message:      messages,
			ResponseCode: http.StatusConflict})
}
