package main

import (
	"fmt"
	"os"

	goledger_api "goledger/goledger-api"
	"goledger/goledger-core/database"
	"goledger/goledger-core/services"
	"goledger/utils"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run ./cmd/db <migrate|seed>")
		os.Exit(1)
	}

	db, err := database.GetConnection()
	if err != nil {
		utils.Log("error", err.Error())
		fmt.Println("database connection failed:", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "migrate":
		if err := services.MigrateAll(db); err != nil {
			utils.Log("error", err.Error())
			fmt.Println("migrate failed:", err)
			os.Exit(1)
		}
		fmt.Println("migrate completed")
	case "seed":
		if err := goledger_api.SetupCasbin(db); err != nil {
			utils.Log("error", err.Error())
			fmt.Println("casbin setup failed:", err)
			os.Exit(1)
		}
		seeder := services.NewSeederService(db)
		if err := seeder.Init(0, false); err != nil {
			utils.Log("error", err.Error())
			fmt.Println("seed failed:", err)
			os.Exit(1)
		}
		fmt.Println("seed completed")
	default:
		fmt.Println("unknown command:", os.Args[1])
		fmt.Println("usage: go run ./cmd/db <migrate|seed>")
		os.Exit(1)
	}
}
