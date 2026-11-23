package main

import (
	"fmt"
	_ "github.com/swaggo/files" // swagger embed files
	"goledger/commons"
	"goledger/goledger-api"
	"goledger/utils"
)

var (
	commit  string
	builtAt string
	builtBy string
	version string
)

// @title CloudLedger API
// @version 0.0.17
// @BasePath /v1

// @Param Authorization header string true "With the bearer started"
// @securitydefinitions.oauth2.password OAuth2Password
// @in header
// @name Authorization
// @tokenUrl http://192.168.100.3/connect/token

func main() {

	go printVersion()
	go setVersion()

	app := &goledger_api.App{}
	err := app.Initialize()
	if err != nil {
		utils.Log("error", err.Error())
	} else {
		_ = app.Run(utils.GetEnvProperty("PORT", nil))
	}

}

func setVersion() {
	commons.SetBuiltAt(builtAt)
	commons.SetBuiltBy(builtBy)
	commons.SetCommit(commit)
	commons.SetVersion(version)
}

func printVersion() {
	fmt.Print("Version info :: ")
	fmt.Printf("version: %s ", version)
	fmt.Printf("commit: %s ", commit)
	fmt.Printf("built @ %s by %s\n", builtAt, builtBy)
}
