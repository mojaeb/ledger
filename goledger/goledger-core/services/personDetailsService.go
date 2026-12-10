package services

import (
	"errors"
	"strings"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

var ErrPersonDetailsRequirePerson = errors.New("contact details can only be assigned to a person account")
var ErrInvalidPersonDetails = errors.New("person roles, addresses, or bank accounts are invalid")

type PersonDetails struct {
	Roles        []models.PersonRole        `json:"roles"`
	Addresses    []models.PersonAddress     `json:"addresses"`
	BankAccounts []models.PersonBankAccount `json:"bank_accounts"`
}

type PersonDetailsService struct {
	DB *gorm.DB
}

func NewPersonDetailsService(db *gorm.DB) *PersonDetailsService {
	return &PersonDetailsService{DB: db}
}

func (s *PersonDetailsService) Get(tenantID int64, personID uint64) (*PersonDetails, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var account models.ExtraAccount
	if err := tx.First(&account, personID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var accountType models.ExtraAccountType
	if err := tx.First(&accountType, account.ExtraAccountTypeId).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if strings.ToLower(strings.TrimSpace(accountType.Key)) != "person" {
		schemaHelper.Rollback(tx)
		return nil, ErrPersonDetailsRequirePerson
	}
	details := &PersonDetails{Roles: []models.PersonRole{}, Addresses: []models.PersonAddress{}, BankAccounts: []models.PersonBankAccount{}}
	if err := tx.Where("extra_account_id = ?", personID).Order("role").Find(&details.Roles).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := tx.Where("extra_account_id = ?", personID).Order("id").Find(&details.Addresses).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := tx.Where("extra_account_id = ?", personID).Order("id").Find(&details.BankAccounts).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return details, nil
}

func (s *PersonDetailsService) Replace(tenantID int64, personID uint64, details *PersonDetails) error {
	if personID == 0 || details == nil || !validPersonRoles(details.Roles) || !validPersonAddresses(details.Addresses) || !validPersonBankAccounts(details.BankAccounts) {
		return ErrInvalidPersonDetails
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var account models.ExtraAccount
	if err := tx.First(&account, personID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	var accountType models.ExtraAccountType
	if err := tx.First(&accountType, account.ExtraAccountTypeId).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if strings.ToLower(strings.TrimSpace(accountType.Key)) != "person" {
		schemaHelper.Rollback(tx)
		return ErrPersonDetailsRequirePerson
	}
	for _, model := range []interface{}{&models.PersonRole{}, &models.PersonAddress{}, &models.PersonBankAccount{}} {
		if err := tx.Unscoped().Where("extra_account_id = ?", personID).Delete(model).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	for i := range details.Roles {
		details.Roles[i].ID = 0
		details.Roles[i].CreatedAt = nil
		details.Roles[i].UpdatedAt = nil
		details.Roles[i].DeletedAt = nil
		details.Roles[i].ExtraAccountID = personID
		details.Roles[i].Role = strings.ToLower(strings.TrimSpace(details.Roles[i].Role))
	}
	for i := range details.Addresses {
		details.Addresses[i].ID = 0
		details.Addresses[i].CreatedAt = nil
		details.Addresses[i].UpdatedAt = nil
		details.Addresses[i].DeletedAt = nil
		details.Addresses[i].ExtraAccountID = personID
	}
	for i := range details.BankAccounts {
		details.BankAccounts[i].ID = 0
		details.BankAccounts[i].CreatedAt = nil
		details.BankAccounts[i].UpdatedAt = nil
		details.BankAccounts[i].DeletedAt = nil
		details.BankAccounts[i].ExtraAccountID = personID
	}
	if len(details.Roles) > 0 {
		if err := tx.Create(&details.Roles).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	if len(details.Addresses) > 0 {
		if err := tx.Create(&details.Addresses).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	if len(details.BankAccounts) > 0 {
		if err := tx.Create(&details.BankAccounts).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	return schemaHelper.Commit(tx).Error
}

func validPersonRoles(roles []models.PersonRole) bool {
	allowed := map[string]bool{"customer": true, "supplier": true, "intermediary": true, "employee": true}
	seen := make(map[string]bool, len(roles))
	for _, role := range roles {
		key := strings.ToLower(strings.TrimSpace(role.Role))
		if !allowed[key] || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

func validPersonAddresses(addresses []models.PersonAddress) bool {
	for _, address := range addresses {
		if strings.TrimSpace(address.Address) == "" {
			return false
		}
	}
	return true
}

func validPersonBankAccounts(accounts []models.PersonBankAccount) bool {
	for _, account := range accounts {
		if strings.TrimSpace(account.AccountNumber) == "" && strings.TrimSpace(account.Sheba) == "" {
			return false
		}
	}
	return true
}
