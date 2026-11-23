package services

import (
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"goledger/utils"
	"gorm.io/gorm"
)

type CurrencyTypeService struct {
	DB *gorm.DB
}

const (
	currencyTypesFilePath = "./data/currencies.json"
)

func NewCurrencyTypeService(db *gorm.DB) *CurrencyTypeService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}

	}
	return &CurrencyTypeService{DB: db}
}

func (cts *CurrencyTypeService) FindAll() models.CurrencyTypes {
	result := models.CurrencyTypes{}

	err := utils.CastJsonFileToModel(currencyTypesFilePath, &result.Currencies)

	if err != nil {
		utils.Log("error", err)
	}

	return result

}

//func (cts *CurrencyTypeService) Validate(name string) bool {
//	result := models.CurrencyTypes{}
//
//	err := utils.CastJsonFileToModel(currencyTypesFilePath, &result.Currencies)
//
//	if err != nil {
//		utils.Log("error", err)
//	}
//
//	return result
//
//}
