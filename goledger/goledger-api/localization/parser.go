package localization

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/config"
)

func (l *Localization) ParseMessage(ctx echo.Context, message map[string]int) []string {
	result := make([]string, 0)
	extraMessage := ""
	for k, v := range message {

		if k == "AccountGroupCode" {
			extraMessage = fmt.Sprintf("%d", config.AccountGroupCodeLength)
		} else if k == "AccountCode" {
			extraMessage = fmt.Sprintf("%d", config.AccountCodeLength)
		} else if k == "RootAccountCode" {
			extraMessage = fmt.Sprintf("%d", config.RootAccountCodeLength)
		} else if k == "ExtraAccountTypeCode" {
			extraMessage = fmt.Sprintf("%d", config.ExtraAccountTypeCodeLength)
		} else if k == "ExtraAccountCode" {
			extraMessage = fmt.Sprintf("%d", config.ExtraAccountsCodeLength)
		}
		fmt.Println(k)
		msg := fmt.Sprintf("%s %s %s", l.LoadMessage(ctx, k),
			l.LoadMessage(ctx, fmt.Sprintf("%d", v)), extraMessage,
		)
		result = append(result, msg)
	}

	return result
}
