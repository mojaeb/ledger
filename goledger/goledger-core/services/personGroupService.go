package services

import (
	"errors"
	"strings"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

var ErrPersonGroupNotFound = errors.New("person group not found")
var ErrPersonGroupInUse = errors.New("person group has child groups or people")
var ErrInvalidPersonGroup = errors.New("person group name and code are required")
var ErrPersonGroupCycle = errors.New("person group cannot be its own ancestor")
var ErrPersonGroupOnlyForPeople = errors.New("person groups can only be assigned to person accounts")
var ErrInvalidPersonSettings = errors.New("invalid person credit, commission, or price level settings")

type PersonGroupService struct {
	DB *gorm.DB
}

func ValidatePersonGroupAssignment(tx *gorm.DB, accountType *models.ExtraAccountType, groupID *uint64) error {
	if groupID == nil {
		return nil
	}
	if accountType == nil || strings.ToLower(strings.TrimSpace(accountType.Key)) != "person" {
		return ErrPersonGroupOnlyForPeople
	}
	var group models.PersonGroup
	if err := tx.First(&group, *groupID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPersonGroupNotFound
		}
		return err
	}
	return nil
}

func ValidatePersonPriceSettings(tx *gorm.DB, accountType *models.ExtraAccountType, account *models.ExtraAccount) error {
	isPerson := accountType != nil && strings.ToLower(strings.TrimSpace(accountType.Key)) == "person"
	hasPersonSettings := account.CreditLimit != 0 || account.CreditMode != "" || account.IsBlacklisted || account.CommissionPercent != 0 || account.DefaultSalePriceLevelID != nil || account.DefaultBuyPriceLevelID != nil
	if !isPerson && hasPersonSettings {
		return ErrPersonGroupOnlyForPeople
	}
	if !isPerson {
		return nil
	}
	if account.CreditLimit < 0 || account.CommissionPercent < 0 || account.CommissionPercent > 100 ||
		(account.CreditMode != "" && account.CreditMode != GuardWarn && account.CreditMode != GuardBlock) {
		return ErrInvalidPersonSettings
	}
	for _, selected := range []struct {
		id      *uint64
		isSale  bool
		purpose string
	}{{account.DefaultSalePriceLevelID, true, "sale"}, {account.DefaultBuyPriceLevelID, false, "purchase"}} {
		if selected.id == nil {
			continue
		}
		var level models.PriceLevel
		if err := tx.First(&level, *selected.id).Error; err != nil {
			return ErrInvalidPersonSettings
		}
		if (selected.isSale && !level.IsSale) || (!selected.isSale && !level.IsPurchase) {
			return ErrInvalidPersonSettings
		}
	}
	return nil
}

func NewPersonGroupService(db *gorm.DB) *PersonGroupService {
	return &PersonGroupService{DB: db}
}

func (s *PersonGroupService) FindAll(tenantID int64) ([]models.PersonGroup, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var groups []models.PersonGroup
	err := tx.Order("code, id").Find(&groups).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return groups, nil
}

func (s *PersonGroupService) Save(tenantID int64, group *models.PersonGroup) error {
	group.Name = strings.TrimSpace(group.Name)
	group.Code = strings.TrimSpace(group.Code)
	group.Parent = nil
	group.Children = nil
	if group.Name == "" || group.Code == "" {
		return ErrInvalidPersonGroup
	}

	tx := schemaHelper.Start(s.DB, tenantID)
	committed := false
	defer func() {
		if !committed {
			schemaHelper.Rollback(tx)
		}
	}()

	if group.ID > 0 {
		var current models.PersonGroup
		if err := tx.First(&current, group.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPersonGroupNotFound
			}
			return err
		}
	}
	if group.ParentID != nil {
		if *group.ParentID == group.ID && group.ID != 0 {
			return ErrPersonGroupCycle
		}
		var parent models.PersonGroup
		if err := tx.First(&parent, *group.ParentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPersonGroupNotFound
			}
			return err
		}
		if group.ID > 0 {
			seen := map[uint64]bool{group.ID: true}
			for parent.ID > 0 {
				if seen[parent.ID] {
					return ErrPersonGroupCycle
				}
				seen[parent.ID] = true
				if parent.ParentID == nil {
					break
				}
				var ancestor models.PersonGroup
				if err := tx.First(&ancestor, *parent.ParentID).Error; err != nil {
					return err
				}
				parent = ancestor
			}
		}
	}
	if err := tx.Save(group).Error; err != nil {
		return err
	}
	schemaHelper.Commit(tx)
	committed = true
	return nil
}

func (s *PersonGroupService) Delete(tenantID int64, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	committed := false
	defer func() {
		if !committed {
			schemaHelper.Rollback(tx)
		}
	}()
	var group models.PersonGroup
	if err := tx.First(&group, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPersonGroupNotFound
		}
		return err
	}
	var children int64
	if err := tx.Model(&models.PersonGroup{}).Where("parent_id = ?", id).Count(&children).Error; err != nil {
		return err
	}
	var people int64
	if err := tx.Model(&models.ExtraAccount{}).Where("person_group_id = ?", id).Count(&people).Error; err != nil {
		return err
	}
	if children > 0 || people > 0 {
		return ErrPersonGroupInUse
	}
	if err := tx.Delete(&group).Error; err != nil {
		return err
	}
	schemaHelper.Commit(tx)
	committed = true
	return nil
}
