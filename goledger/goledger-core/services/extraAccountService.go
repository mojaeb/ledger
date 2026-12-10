package services

import (
	"errors"
	"fmt"
	"github.com/360EntSecGroup-Skylar/excelize/v2"
	"goledger/commons"
	"goledger/config"
	commons2 "goledger/goledger-core/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
	"mime/multipart"
	"strconv"
	"strings"
)

type ExtraAccountService struct {
	DB *gorm.DB
}

func NewExtraAccountService(db *gorm.DB) *ExtraAccountService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}
	}
	return &ExtraAccountService{DB: db}
}

func (extraAccountService *ExtraAccountService) GetNextCode(db *gorm.DB, exTypeId uint64, exTypeCode int) (int, error) {
	var code int
	err := db.Unscoped().Model(&models.ExtraAccount{}).
		Select("coalesce(max(code), 0)").
		Where("extra_account_type_id=?", exTypeId).Row().Scan(&code)
	if err != nil {
		return 0, err
	}
	code = code + 1

	if code == 1 {
		formatString := fmt.Sprintf("%d%%0%dd", exTypeCode, config.ExtraAccountsCodeLength)
		codeStr := fmt.Sprintf(formatString, code)
		code, _ = strconv.Atoi(codeStr)
	}
	return code, nil
}

// This function reads the ExtraAccountId model from the input and stores it in the database.
func (extraAccountService *ExtraAccountService) Create(extraAccount models.ExtraAccount, codeStr string) (*models.ExtraAccount, error) {
	db := extraAccountService.DB

	//	extraAccountsTbl := utils.GetTableSchema(extraAccount.TenantId, tables.ExtraAccounts)
	tx := schemaHelper.Start(db, extraAccount.TenantId)

	extraAccount.Timestamp = extraAccount.Timestamp.UTC()

	extraAccountType, err := NewExtraAccountTypeService(tx).FindById(uint(extraAccount.ExtraAccountTypeId), int(extraAccount.TenantId))
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	if extraAccountType.ID == 0 {
		schemaHelper.Rollback(tx)
		return nil, errors.New(error_messages.ExtraAccountTypeNotFound)
	}
	if err := ValidatePersonGroupAssignment(tx, extraAccountType, extraAccount.PersonGroupID); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := ValidatePersonPriceSettings(tx, extraAccountType, &extraAccount); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	var code int
	if strings.Trim(codeStr, " ") == "" {
		code, err = extraAccountService.GetNextCode(tx, extraAccountType.ID, extraAccountType.Code)
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
	} else {
		code, err = utils.ConcatStringsToInt(extraAccountType.Code, codeStr)
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}

	var exists models.ExtraAccount
	err = tx.Model(&models.ExtraAccount{}).Select("id, code").Where("code =?", code).Find(&exists).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	if exists.ID > 0 {
		schemaHelper.Rollback(tx)
		return nil, errors.New(error_messages.ExtraAccountCodeAlreadyExists)
	}

	extraAccount.Code = code
	// check query error .
	query := tx.Model(&models.ExtraAccount{}).Create(&extraAccount)
	if query.Error != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", query.Error.Error())
		return nil, query.Error
	}

	schemaHelper.Commit(tx)

	return &extraAccount, nil
}

// This function finds ExtraAccountId by given id and returns funded ExtraAccountId
func (extraAccountService *ExtraAccountService) FindById(id uint64, tenantId int) *models.ExtraAccount {
	extraAccount := models.ExtraAccount{}
	//db := extraAccountService.DB
	//extraAccountsTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccounts)
	//
	//db.Table(extraAccountsTbl).Where("id=?", id).Find(&extraAccount)

	tx := schemaHelper.Start(extraAccountService.DB, int64(tenantId))

	if err := tx.Model(&models.ExtraAccount{}).Where("id=?", id).Find(&extraAccount).Error; err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())

		return nil
	}

	schemaHelper.Commit(tx)

	return &extraAccount
}

/**
* remove ExtraAccountId from database by given ExtraAccountId id
* If the ExtraAccountId is deleted, code 1 will be returned
* Otherwise, code 0 will be returned
 */
func (extraAccountService *ExtraAccountService) DeleteById(id uint64, tenantId int, db *gorm.DB) error {

	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(extraAccountService.DB, int64(tenantId))
	} else {
		tx = db
	}

	var extraAccountTransactionCount int64 = 0

	// get extraAccount turnover counts
	err := tx.Model(&models.Transaction{}).Where("extra_account_id=?", id).Count(&extraAccountTransactionCount).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}
	// If extraAccount has a transaction, it should not be deleted.
	if extraAccountTransactionCount > 0 {
		err = errors.New(error_messages.DeleteExtraAccountCodeNotAllowed)
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	err = tx.Delete(&models.ExtraAccount{}, id).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}
	if db == nil {
		schemaHelper.Commit(tx)
	}
	return nil
}

// This function returns array of ExtraAccounts
func (extraAccountService *ExtraAccountService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering, ignorePagination bool) commons.ResultSet {
	schema := utils.GetSchemaPrefix(int64(tenantId))
	//tx:= schemaHelper.Start(extraAccountService.DB, int64(tenantId))
	//if strings.Trim(typeFilter," ") != "" {
	////	tx = tx.Joins("JOIN extra_account_types t ON extra_accounts.extra_account_type_id = t.id AND  t.key= ?", typeFilter)
	//	tx = tx.Joins("ExtraAccountType").Where("extra_account_types.key=?", typeFilter)
	//}
	params := &helpers.FindAllParams{
		TenantId: tenantId,
		Schema:   schema,
		Db:       extraAccountService.DB,
		Model:    models.ExtraAccount{},
		OrderBy:  orderBy,
		Filters:  filters,
		Page:     page,
		PerPage:  perPage,
		//	PreLoads:          &[]string{"ExtraAccountType"},
		//PreloadConditions: &commons.PreloadConditions{ "ExtraAccountType" : commons.PreloadCondition{Key: "key", Value: typeFilter}},
		IgnoreTransaction: false,
		IgnorePagination:  ignorePagination,
	}

	resultSet := helpers.FindAllGeneric(params)

	return resultSet
}

// This function updates the given ExtraAccountId
func (extraAccountService *ExtraAccountService) Update(extraAccount *models.ExtraAccount, codeStr string) (*models.ExtraAccount, error) {
	tx := schemaHelper.Start(extraAccountService.DB, extraAccount.TenantId)
	//	extraAccountsTbl := utils.GetTableSchema(extraAccount.TenantId, tables.ExtraAccounts)
	extraAccount.Timestamp = extraAccount.Timestamp.UTC()

	extraAccountType, err := NewExtraAccountTypeService(tx).FindById(uint(extraAccount.ExtraAccountTypeId), int(extraAccount.TenantId))
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	if extraAccountType.ID == 0 {
		schemaHelper.Rollback(tx)
		return nil, errors.New(error_messages.ExtraAccountNotFound)
	}
	if err := ValidatePersonGroupAssignment(tx, extraAccountType, extraAccount.PersonGroupID); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := ValidatePersonPriceSettings(tx, extraAccountType, extraAccount); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	code, err := utils.ConcatStringsToInt(extraAccountType.Code, codeStr)

	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	var originalAcc models.ExtraAccount
	err = tx.Model(&models.ExtraAccount{}).Find(&originalAcc, extraAccount.ID).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}

	if originalAcc.ID == 0 {
		err = errors.New(error_messages.ExtraAccountNotFound)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if code != originalAcc.Code {
		count := int64(0)
		err = tx.Model(&models.ExtraAccount{}).Where("code= ?  and deleted_at is null", code).Count(&count).Error
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if count > 0 {
			err = errors.New(error_messages.ExtraAccountCodeAlreadyExists)
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}
	extraAccount.Code = code

	query := tx.Model(&models.ExtraAccount{}).Where("id=?", extraAccount.ID).Select("*").Updates(&extraAccount)
	if query.Error != nil {
		utils.Log("error", query.Error)
		schemaHelper.Rollback(tx)
		return nil, query.Error
	}
	schemaHelper.Commit(tx)
	return extraAccount, nil
}

func (extraAccountService *ExtraAccountService) GetAccounts(id int, tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) []models.Account {
	db := extraAccountService.DB
	var result []models.Account
	extraAccount := extraAccountService.FindById(uint64(id), tenantId)
	accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	extraAccountTypeAccountsTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccountTypesAccountsRelations)
	joinQueryStr := fmt.Sprintf("join %s exa on %s.id = exa.account_id  AND exa.extra_account_type_id=?", extraAccountTypeAccountsTbl, accountsTbl)
	db.Table(accountsTbl).
		Select("accounts.id as id, accounts.code as code, accounts.name as name, accounts.group_id as group_id, accounts.has_children as has_children, accounts.is_root as is_root, accounts.parent_id as parent_id ").
		Joins(joinQueryStr, extraAccount.ExtraAccountTypeId).
		Where("accounts.deleted_at IS NULL").
		Scan(&result)

	return result

}

func (extraAccountService *ExtraAccountService) GetTransactionsCount(extraAccount *models.ExtraAccount) int64 {
	var count int64 = 0
	transactionsTbl := utils.GetTableSchema(extraAccount.TenantId, tables.ExtraAccounts)
	extraAccountService.DB.Table(transactionsTbl).Where("extra_account_id=?", extraAccount.ID).Count(&count)
	return count
}

func (extraAccountService *ExtraAccountService) MapDtoToExtraAccount(extraAccount *models.ExtraAccount, dto dtos.ExtraAccountDTO) {

	extraAccount.Name = dto.Name
	extraAccount.Status = dto.Status
	extraAccount.ExtraAccountTypeId = uint64(dto.ExtraAccountTypeId)
	extraAccount.PersonGroupID = dto.PersonGroupID
	extraAccount.CreditLimit = dto.CreditLimit
	if dto.CreditMode != "" {
		extraAccount.CreditMode = dto.CreditMode
	}
	if dto.IsBlacklisted != nil {
		extraAccount.IsBlacklisted = *dto.IsBlacklisted
	}
	extraAccount.DefaultSalePriceLevelID = dto.DefaultSalePriceLevelID
	extraAccount.DefaultBuyPriceLevelID = dto.DefaultBuyPriceLevelID
	extraAccount.CommissionPercent = dto.CommissionPercent
	extraAccount.Modified = dto.Modified
	extraAccount.Timestamp = dto.Timestamp
	extraAccount.Meta = &dto.Meta
}

func (extraAccountService *ExtraAccountService) FindByCode(code int, tenantId uint64) *models.ExtraAccount {
	db := extraAccountService.DB
	extraAccountsTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccounts)
	extraAccount := models.ExtraAccount{}
	db.Table(extraAccountsTbl).Where("code=?", code).Find(&extraAccount)
	return &extraAccount
}

func (extraAccountService *ExtraAccountService) FindByExternalCode(externalCode string, extraAccountTypeId uint64, tenantId uint64) *models.ExtraAccount {
	db := extraAccountService.DB
	extraAccountsTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccounts)
	extraAccount := models.ExtraAccount{}
	db.Table(extraAccountsTbl).Where("external_code=? AND extra_account_type_id=?", externalCode, extraAccountTypeId).Find(&extraAccount)
	return &extraAccount
}
func (extraAccountService *ExtraAccountService) FindByName(name string, extraAccountTypeId uint64, tenantId uint64) *models.ExtraAccount {
	db := extraAccountService.DB
	extraAccountsTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccounts)
	extraAccount := models.ExtraAccount{}
	db.Table(extraAccountsTbl).Where("name=? AND extra_account_type_id=?", name, extraAccountTypeId).Find(&extraAccount)
	return &extraAccount
}

func (extraAccountService *ExtraAccountService) FindByType(filter string, accountType string, tenantId uint64) *[]models.ExtraAccount {
	result, err := extraAccountService.findByType(filter, accountType, tenantId, 0, 0)
	if err != nil {
		utils.Log("error", err.Error)
		return &[]models.ExtraAccount{}
	}
	return &result
}

func (extraAccountService *ExtraAccountService) FindByTypePage(filter, accountType string, tenantId, afterID uint64) ([]models.ExtraAccount, uint64, error) {
	const pageSize = 50
	accounts, err := extraAccountService.findByType(filter, accountType, tenantId, afterID, pageSize+1)
	if err != nil {
		return nil, 0, err
	}
	if len(accounts) > pageSize {
		return accounts[:pageSize], accounts[pageSize-1].ID, nil
	}
	return accounts, 0, nil
}

func (extraAccountService *ExtraAccountService) findByType(filter, accountType string, tenantId, afterID uint64, limit int) ([]models.ExtraAccount, error) {
	result := []models.ExtraAccount{}
	tx := schemaHelper.Start(extraAccountService.DB, int64(tenantId))
	filter = strings.Trim(filter, " ")
	query := tx.Model(&models.ExtraAccount{}).Select("extra_accounts.*").
		Joins("join extra_account_types t on t.id = extra_accounts.extra_account_type_id and t.key=? ", accountType)

	if limit > 0 {
		if filter != "" {
			query = query.Where("extra_accounts.name ILIKE ?", "%"+filter+"%")
		}
		query = query.Where("extra_accounts.id > ?", afterID).Order("extra_accounts.id asc").Limit(limit)
	} else {
		if filter != "" {
			query = query.Where("extra_accounts.name like ?", "%"+filter+"%")
		}
		query = query.Order("extra_accounts.name asc")
	}
	if err := query.Find(&result).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	schemaHelper.Commit(tx)
	return result, nil
}

func (extraAccountService *ExtraAccountService) CreateByExternalCode(
	extraKey string,
	externalCode string,
	name string,
	meta *commons2.JSONB,
	tenantId uint64,
	db *gorm.DB) (*models.ExtraAccount, error) {

	var tx *gorm.DB
	if db != nil {
		tx = db
	} else {
		tx = schemaHelper.Start(extraAccountService.DB, int64(tenantId))
	}

	var extraAccountType models.ExtraAccountType
	if err := tx.Where("key = ?", extraKey).First(&extraAccountType).Error; err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	var existing models.ExtraAccount
	if err := tx.Where("external_code = ? AND extra_account_type_id = ?", externalCode, extraAccountType.ID).Find(&existing).Error; err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}
	if existing.ID != 0 {
		if db == nil {
			schemaHelper.Commit(tx)
		}
		return &existing, nil
	}

	var code int
	if extraAccountType.ID > 0 {

		_code, err := extraAccountService.GetNextCode(tx, extraAccountType.ID, extraAccountType.Code)
		if err != nil {
			utils.Log("error", err.Error())
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}

		code = _code
	} else {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, errors.New(fmt.Sprintf("%s extraAccountService|%s extraAccountService", error_messages.AccountGroupNotFoundWithCode, extraKey))
	}

	//exCode, _ := utils.ConvertStringToInt(externalCode)

	{

		codeStr := fmt.Sprintf("%d", code)

		//codeStr := fmt.Sprintf("%d", code)
		extraAccountCodeMaxLength := config.ExtraAccountTypeCodeLength + config.ExtraAccountsCodeLength
		if len(codeStr) > extraAccountCodeMaxLength {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, fmt.Errorf("%s|%d", error_messages.ExtraAccountCodeLenError, extraAccountCodeMaxLength)
		}

		extraAccountModel := models.ExtraAccount{
			Name:               name,
			Code:               code,
			Status:             "active",
			ExternalCode:       externalCode,
			ExtraAccountTypeId: extraAccountType.ID,
			Meta:               meta,
		}
		err := tx.Model(&models.ExtraAccount{}).Save(&extraAccountModel).Error
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}

		if db == nil {
			schemaHelper.Commit(tx)
		}
		return &extraAccountModel, nil
	}
}

func (extraAccountService *ExtraAccountService) GetExcelReport(data []models.ExtraAccount, tenantId int64) ([]byte, error) {

	f := excelize.NewFile()

	service := NewExtraAccountTypeService(extraAccountService.DB)

	cols := make([]string, 0)
	metaColumns := make([]string, 0)
	cols = append(cols, "نام حساب", "کد حساب")
	sheetName := "Sheet1"

	if len(data) == 0 {
		return nil, errors.New(error_messages.EmptyDataList)
	}

	extraAccountType, err := service.FindById(uint(data[0].ExtraAccountTypeId), int(tenantId))

	if err != nil {
		return nil, err
	}

	if extraAccountType.MetaProperties == nil {
		utils.Log("error", error_messages.MetaPropertiesIsNull)
		return nil, errors.New(error_messages.MetaPropertiesIsNull)
	}

	i := 0
	for _, v := range extraAccountType.MetaProperties {
		cols = append(cols, v.Key)
		metaColumns = append(metaColumns, v.Key)
		i++
		err := f.InsertRow(sheetName, i+2)
		if err != nil {
			return nil, err
		}
	}

	for _, col := range cols {
		f.InsertCol(sheetName, col)
	}

	cellNum := 0
	for _, record := range data {
		var meta commons2.JSONB
		if record.Meta != nil {
			meta = *record.Meta
		}
		cellNum++
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", cellNum), record.Name)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", cellNum), record.Code)

		// skip the accountName and accountCode columns
		metasColNum := 2
		for _, col := range metaColumns {
			metasColNum++
			cell := utils.GetExcelCellName(metasColNum, cellNum)
			val := meta[col]

			if col == "person_type" {
				if val == "c" {
					val = "حقوقی"
				} else if val == "p" {

					val = "حقیقی"
				}
			}
			err := f.SetCellValue(sheetName, cell, val)

			if err != nil {
				utils.Log("error", err.Error())
				return nil, err
			}
		}
		// reset
		metasColNum = 2
	}

	err = f.InsertRow(sheetName, 1)
	if err != nil {
		return nil, err
	}

	err = f.SetSheetRow(sheetName, "A1", &cols)
	if err != nil {
		return nil, err
	}

	// get generated excel'extraAccountService columns
	cls, err := f.GetCols(sheetName)
	for idx, _ := range cls {
		colName, err := excelize.ColumnNumberToName(idx + 1)
		if err != nil {
			return nil, err
		}
		cellValue, _ := f.GetCellValue(sheetName, fmt.Sprintf("%s1", colName))

		// get cell value and compare with meta key and replace with meta title
		for _, meta := range extraAccountType.MetaProperties {
			if cellValue == meta.Key {
				err = f.SetCellValue(sheetName, fmt.Sprintf("%s1", colName), meta.Title)

				if err != nil {
					utils.Log("error", err.Error())
					return nil, err
				}
			}
		}

	}

	err = utils.SetExcelCellWidth(f, sheetName)

	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	buffer, err := f.WriteToBuffer()

	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	return buffer.Bytes(), nil

}

// PreviewExcelFile parses the same rows that import will process without writing accounts.
func (s *ExtraAccountService) PreviewExcelFile(file *multipart.FileHeader, key string, tenantID int64) ([]models.ExtraAccount, error) {
	if file == nil {
		return nil, errors.New(error_messages.FileIsEmpty)
	}
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	workbook, err := excelize.OpenReader(src)
	if err != nil {
		return nil, err
	}
	sheets := workbook.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New(error_messages.SheetListIsEmpty)
	}
	accountType := NewExtraAccountTypeService(s.DB).FindByKey(key, uint64(tenantID))
	if accountType == nil || accountType.ID == 0 {
		return nil, errors.New(error_messages.InvalidExtraAccountKey)
	}
	rows, err := workbook.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	return parseExtraAccountExcelRows(rows, accountType)
}

func parseExtraAccountExcelRows(rows [][]string, accountType *models.ExtraAccountType) ([]models.ExtraAccount, error) {
	accounts := make([]models.ExtraAccount, 0)
	if len(rows) == 0 {
		return accounts, nil
	}
	columns := make(map[string]int)
	for i, cell := range rows[0] {
		if i >= 2 {
			columns[strings.TrimSpace(cell)] = i
		}
	}
	seen := make(map[string]bool)
	for index, row := range rows[1:] {
		if len(row) < 2 {
			continue
		}
		name, externalCode := strings.TrimSpace(row[0]), strings.TrimSpace(row[1])
		if name == "" || externalCode == "" || seen[externalCode] {
			continue
		}
		meta := commons2.JSONB{}
		for _, property := range accountType.MetaProperties {
			i, exists := columns[property.Key]
			if !exists {
				i, exists = columns[property.Title]
			}
			if !exists {
				continue
			}
			value := ""
			if i < len(row) {
				value = strings.TrimSpace(row[i])
			}
			if property.Required && value == "" {
				return nil, fmt.Errorf("row %d: %s is required", index+2, property.Key)
			}
			if property.Key == "person_type" {
				switch value {
				case "0", "p", "حقیقی":
					value = "p"
				case "1", "c", "حقوقی":
					value = "c"
				default:
					return nil, fmt.Errorf("row %d: %s", index+2, error_messages.PersonTypeInvalidError)
				}
			}
			meta[property.Key] = value
		}
		seen[externalCode] = true
		accounts = append(accounts, models.ExtraAccount{
			Name: name, ExternalCode: externalCode, ExtraAccountTypeId: accountType.ID, Meta: &meta,
		})
	}
	return accounts, nil
}

func (s *ExtraAccountService) CreateByExcelFile(file *multipart.FileHeader, key string, tenantID int64) error {
	accounts, err := s.PreviewExcelFile(file, key, tenantID)
	if err != nil {
		return err
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(fmt.Sprintf("SET LOCAL search_path TO tenant_%d", tenantID)).Error; err != nil {
			return err
		}
		if err := tx.Exec("LOCK TABLE extra_accounts IN SHARE ROW EXCLUSIVE MODE").Error; err != nil {
			return err
		}
		for _, account := range accounts {
			if _, err := s.CreateByExternalCode(key, account.ExternalCode, account.Name, account.Meta, uint64(tenantID), tx); err != nil {
				return err
			}
		}
		return nil
	})
}
