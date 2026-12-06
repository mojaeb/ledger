package main

import (
	"fmt"
	"os"
	"strconv"

	goledger_api "goledger/goledger-api"
	"goledger/goledger-api/globals"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run ./cmd/db <migrate|seed|seed-default-roles>")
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
	case "seed-default-roles":
		if err := goledger_api.SetupCasbin(db); err != nil {
			utils.Log("error", err.Error())
			fmt.Println("casbin setup failed:", err)
			os.Exit(1)
		}
		var tenants []models.Tenant
		if err := db.Find(&tenants).Error; err != nil {
			utils.Log("error", err.Error())
			fmt.Println("tenant lookup failed:", err)
			os.Exit(1)
		}
		for _, tenant := range tenants {
			domain := strconv.FormatInt(int64(tenant.ID), 10)
			added := map[string]int{}
			for _, role := range services.DefaultRoleNames {
				for _, policy := range services.DefaultRolePolicies(role) {
					ok, err := globals.CasbinEnforcer.AddPolicy(role, domain, policy[0], policy[1])
					if err != nil {
						utils.Log("error", err.Error())
						fmt.Printf("tenant %d: policy seed failed\n", tenant.ID)
						os.Exit(1)
					}
					if ok {
						added[role]++
					}
				}
			}
			fmt.Printf("tenant %d: accountant=%d storekeeper=%d seller=%d\n", tenant.ID,
				added["accountant"], added["storekeeper"], added["seller"])
		}
		fmt.Printf("default role policies seeded for %d tenants\n", len(tenants))
	default:
		fmt.Println("unknown command:", os.Args[1])
		fmt.Println("usage: go run ./cmd/db <migrate|seed|seed-default-roles>")
		os.Exit(1)
	}
}
