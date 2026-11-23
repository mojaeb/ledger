package localization

import (
	"encoding/json"
	"github.com/labstack/echo/v4"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"goledger/commons"
	"strings"
)

type Localization struct {
	bundle *i18n.Bundle
}

// currently this languages supported .
var supportedLanguages []string = []string{
	"en", "fa", "ar",
}

// it returns new localization with default configs .
func NewLocalization() *Localization {
	l := Localization{}
	bundle := i18n.NewBundle(
		language.English, // default language
	)

	// use json format to process message files .
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

	// load languages files from data/localization directory .
	bundle.MustLoadMessageFile("data/localization/en.json")
	bundle.MustLoadMessageFile("data/localization/fa.json")
	bundle.MustLoadMessageFile("data/localization/ar.json")

	l.bundle = bundle
	return &l
}

// get message from json files by given key .
func (l *Localization) LoadMessage(c echo.Context, key string) string {

	// default language is farsi if the x-access-language header is not set in request .
	lang := "fa"
	XAccessLanguage := c.Request().Header.Get("x-access-language")
	if XAccessLanguage != "" {
		for i := range supportedLanguages {
			// check if the user is sending a valid language .
			if XAccessLanguage == supportedLanguages[i] {
				lang = XAccessLanguage
			}
		}
	}

	loc := i18n.NewLocalizer(l.bundle, lang)
	msg, err := loc.Localize(&i18n.LocalizeConfig{
		MessageID: key,
	})

	if err != nil || strings.Trim(msg, " ") == "" {
		msg = key
	}
	return msg
}

func (l *Localization) GetResponseWithError(ctx *echo.Context, err error) *commons.ApiResponse {
	return &commons.ApiResponse{
		Message:      l.LoadMessage(*ctx, err.Error()),
		ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
		Data:         nil,
	}
}
