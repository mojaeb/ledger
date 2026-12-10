package services

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

var ErrInvoicePrintPreset = errors.New("invalid invoice print preset")

const invoicePrintDocType = "invoice"

type InvoicePrintPresets struct {
	DB *gorm.DB
}

func ValidateInvoicePrintPreset(preset models.InvoicePrintPreset) error {
	if strings.TrimSpace(preset.Name) == "" || utf8.RuneCountInString(preset.Name) > 160 ||
		utf8.RuneCountInString(preset.Title) > 160 || utf8.RuneCountInString(preset.Footer) > 500 {
		return ErrInvoicePrintPreset
	}
	switch preset.Paper {
	case "a4", "a5", "thermal":
		return nil
	default:
		return ErrInvoicePrintPreset
	}
}

func decodeInvoicePrintPreset(row models.PrintTemplate) (models.InvoicePrintPreset, error) {
	var preset models.InvoicePrintPreset
	if err := json.Unmarshal([]byte(row.Content), &preset); err != nil {
		return preset, err
	}
	preset.ID, preset.Name, preset.Paper, preset.Footer = row.ID, row.Name, row.Paper, row.Footer
	return preset, nil
}

func (s InvoicePrintPresets) List(tenantID int64) ([]models.InvoicePrintPreset, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer tx.Rollback()
	var rows []models.PrintTemplate
	if err := tx.Where("doc_type = ?", invoicePrintDocType).Order("name ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	presets := make([]models.InvoicePrintPreset, 0, len(rows))
	for _, row := range rows {
		preset, err := decodeInvoicePrintPreset(row)
		if err != nil {
			return nil, err
		}
		presets = append(presets, preset)
	}
	return presets, nil
}

func (s InvoicePrintPresets) Get(tenantID int64, id uint64) (models.InvoicePrintPreset, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer tx.Rollback()
	var row models.PrintTemplate
	if err := tx.Where("doc_type = ?", invoicePrintDocType).First(&row, id).Error; err != nil {
		return models.InvoicePrintPreset{}, err
	}
	return decodeInvoicePrintPreset(row)
}

func (s InvoicePrintPresets) Save(tenantID int64, preset *models.InvoicePrintPreset) error {
	preset.Name, preset.Title, preset.Footer = strings.TrimSpace(preset.Name), strings.TrimSpace(preset.Title), strings.TrimSpace(preset.Footer)
	if err := ValidateInvoicePrintPreset(*preset); err != nil {
		return err
	}
	options := *preset
	options.ID, options.Name, options.Paper, options.Footer = 0, "", "", ""
	content, err := json.Marshal(options)
	if err != nil {
		return err
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	defer tx.Rollback()
	if preset.ID == 0 {
		row := models.PrintTemplate{DocType: invoicePrintDocType, Name: preset.Name, Paper: preset.Paper, Content: string(content), Footer: preset.Footer}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		preset.ID = row.ID
	} else {
		result := tx.Model(&models.PrintTemplate{}).Where("doc_type = ? AND id = ?", invoicePrintDocType, preset.ID).
			Updates(map[string]interface{}{"name": preset.Name, "paper": preset.Paper, "content": string(content), "footer": preset.Footer})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
	}
	return schemaHelper.Commit(tx).Error
}

func (s InvoicePrintPresets) Delete(tenantID int64, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer tx.Rollback()
	result := tx.Where("doc_type = ? AND id = ?", invoicePrintDocType, id).Delete(&models.PrintTemplate{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return schemaHelper.Commit(tx).Error
}
