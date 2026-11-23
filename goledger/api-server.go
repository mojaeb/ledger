package main

import (
	"fmt"
	"log"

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

	setVersion()
	printVersion()

	app := &goledger_api.App{}
	if err := app.Initialize(); err != nil {
		log.Fatalf("initialize API: %v", err)
	}
	if err := app.Run(utils.GetEnvProperty("PORT", nil)); err != nil {
		log.Fatalf("run API: %v", err)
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
