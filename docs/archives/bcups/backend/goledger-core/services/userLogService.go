package services

import (
	"fmt"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/utils"
	"gorm.io/gorm"
)

type UserLogService struct {
	db *gorm.DB
}

func NewUserLogService(db *gorm.DB) *UserLogService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}
	}
	return &UserLogService{db: db}
}

// create action log for user actions by given data for specified user and tenant id .
func (service *UserLogService) CreateLog(tenantId int, authenticatedUsername interface{}, actionName string, description string, payload interface{}) {

	tx := schemaHelper.Start(service.db, int64(tenantId))

	//payload = payload.(json.RawMessage)
	username := fmt.Sprintf("%s", authenticatedUsername)

	log := models.UserLog{
		Username:   username,
		ActionName: actionName, Description: description,
		//Payload: json.RawMessage{},
	}
	//p, err := json.Marshal(&payload)
	//if err != nil {
	//	utils.Log("error", err.Error())
	//} else {
	//	json.Unmarshal([]byte(p), &log.Payload)
	//}
	//	log.Payload = payload.(*commons.JSONB)
	log.Payload = nil
	log.TenantId = int64(tenantId)

	if err := tx.Save(&log).Error; err != nil {
		schemaHelper.Rollback(tx)
	}

	schemaHelper.Commit(tx)
}
