package services

import (
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

type ChequePrintService struct {
	DB *gorm.DB
}

func NewChequePrintService(db *gorm.DB) *ChequePrintService {
	return &ChequePrintService{DB: db}
}

func (s *ChequePrintService) ListTemplates(tenantID int64) ([]models.ChequePrintTemplate, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var templates []models.ChequePrintTemplate
	if err := tx.Order("bank_name asc, id asc").Find(&templates).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return templates, nil
}

// SaveTemplate creates (ID == 0) or replaces a template. Only one default template exists per bank.
func (s *ChequePrintService) SaveTemplate(tenantID int64, t *models.ChequePrintTemplate) error {
	if err := ValidatePrintTemplate(t); err != nil {
		return err
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if t.IsDefault {
		if err := tx.Model(&models.ChequePrintTemplate{}).Where("bank_name = ? AND id <> ?", t.BankName, t.ID).
			Update("is_default", false).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	if err := tx.Save(t).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *ChequePrintService) DeleteTemplate(tenantID int64, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Delete(&models.ChequePrintTemplate{}, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// Layout resolves a stored template for the given data.
func (s *ChequePrintService) Layout(tenantID int64, templateID uint64, data ChequePrintData) ([]ChequePrintItem, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var t models.ChequePrintTemplate
	if err := tx.First(&t, templateID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return BuildChequePrint(&t, data)
}
