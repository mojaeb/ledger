package services

import (
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"reflect"
)

type BaseService struct {
	DB        *gorm.DB
	ModelType reflect.Type
}

func (s *BaseService) FindByIdBase(tenantId int64, id uint64) (interface{}, error) {
	tx := schemaHelper.Start(s.DB, tenantId)

	model := reflect.New(s.ModelType).Elem()
	err := tx.Model(s.ModelType).Find(model.Interface(), id).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	result := model.Interface()
	return result, nil
}
