package services

import (
	"errors"
	"fmt"
	"github.com/360EntSecGroup-Skylar/excelize/v2"
	"github.com/lib/pq"
	"goledger/commons"
	"goledger/config"
	commons2 "goledger/goledger-core/commons"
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

type ProductService struct {
	DB *gorm.DB
}

type BulkProductUpdate struct {
	IDs              []uint64                    `json:"ids"`
	CategoryID       *uint64                     `json:"category_id,omitempty"`
	MinimumInventory *float64                    `json:"minimum_inventory,omitempty"`
	Brand            *string                     `json:"brand,omitempty"`
	Availability     *models.ProductAvailability `json:"availability,omitempty"`
	PriceLevelID     *uint64                     `json:"price_level_id,omitempty"`
	Price            *float64                    `json:"price,omitempty"`
	BigUnitPrice     *float64                    `json:"big_unit_price,omitempty"`
	MinPrice         *float64                    `json:"min_price,omitempty"`
	MaxPrice         *float64                    `json:"max_price,omitempty"`
}

func NewProductService(db *gorm.DB) *ProductService {

	return &ProductService{DB: db}
}

func (s *ProductService) BulkUpdate(tenantID int64, input BulkProductUpdate) error {
	hasPriceChanges := input.Price != nil || input.BigUnitPrice != nil || input.MinPrice != nil || input.MaxPrice != nil
	if len(input.IDs) == 0 || (input.CategoryID == nil && input.MinimumInventory == nil && input.Brand == nil && input.Availability == nil && !hasPriceChanges) {
		return errors.New("product ids and at least one update field are required")
	}
	if hasPriceChanges && (input.PriceLevelID == nil || *input.PriceLevelID == 0) {
		return errors.New("price level is required for price updates")
	}
	for _, value := range []*float64{input.Price, input.BigUnitPrice, input.MinPrice, input.MaxPrice} {
		if value != nil && *value < 0 {
			return errors.New("product prices cannot be negative")
		}
	}
	if input.MinPrice != nil && input.MaxPrice != nil && *input.MaxPrice > 0 && *input.MinPrice > *input.MaxPrice {
		return ErrInvalidProductPrice
	}
	if input.MinimumInventory != nil && *input.MinimumInventory < 0 {
		return errors.New("minimum inventory cannot be negative")
	}
	if input.Availability != nil && *input.Availability != models.ProductInStock && *input.Availability != models.ProductOutOfStock && *input.Availability != models.ProductPreOrder {
		return errors.New("invalid product availability")
	}
	updates := map[string]interface{}{}
	if input.CategoryID != nil {
		updates["category_id"] = *input.CategoryID
	}
	if input.MinimumInventory != nil {
		updates["minimum_inventory"] = *input.MinimumInventory
	}
	if input.Brand != nil {
		updates["brand"] = strings.TrimSpace(*input.Brand)
	}
	if input.Availability != nil {
		updates["availability"] = *input.Availability
	}
	ids := make([]uint64, 0, len(input.IDs))
	seen := make(map[uint64]bool, len(input.IDs))
	for _, id := range input.IDs {
		if id == 0 {
			return errors.New("invalid product id")
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if hasPriceChanges {
		var level models.PriceLevel
		if err := tx.First(&level, *input.PriceLevelID).Error; err != nil {
			schemaHelper.Rollback(tx)
			return ErrInvalidPriceLevel
		}
	}
	if input.CategoryID != nil && *input.CategoryID > 0 {
		var categoryCount int64
		if err := tx.Model(&models.ProductCategory{}).Where("id = ?", *input.CategoryID).Count(&categoryCount).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		} else if categoryCount == 0 {
			schemaHelper.Rollback(tx)
			return errors.New("product category not found")
		}
	}
	var count int64
	if err := tx.Model(&models.Product{}).Where("id IN ?", ids).Count(&count).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if count != int64(len(ids)) {
		schemaHelper.Rollback(tx)
		return errors.New("one or more products were not found")
	}
	if err := tx.Model(&models.Product{}).Where("id IN ?", ids).Updates(updates).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if hasPriceChanges {
		var products []models.Product
		if err := tx.Select("id").Where("id IN ?", ids).Find(&products).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
		for _, product := range products {
			var price models.ProductPrice
			err := tx.Where("product_id = ? AND price_level_id = ?", product.ID, *input.PriceLevelID).First(&price).Error
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				schemaHelper.Rollback(tx)
				return err
			}
			price.ProductID = product.ID
			price.PriceLevelID = *input.PriceLevelID
			if input.Price != nil {
				price.Price = *input.Price
			}
			if input.BigUnitPrice != nil {
				price.BigUnitPrice = *input.BigUnitPrice
			}
			if input.MinPrice != nil {
				price.MinPrice = *input.MinPrice
			}
			if input.MaxPrice != nil {
				price.MaxPrice = *input.MaxPrice
			}
			if price.MaxPrice > 0 && price.MinPrice > price.MaxPrice {
				schemaHelper.Rollback(tx)
				return ErrInvalidProductPrice
			}
			if price.ID == 0 {
				if err := tx.Create(&price).Error; err != nil {
					schemaHelper.Rollback(tx)
					return err
				}
			} else if err := tx.Model(&price).Updates(map[string]interface{}{
				"price": price.Price, "big_unit_price": price.BigUnitPrice,
				"min_price": price.MinPrice, "max_price": price.MaxPrice,
			}).Error; err != nil {
				schemaHelper.Rollback(tx)
				return err
			}
		}
	}
	schemaHelper.Commit(tx)
	return nil
}

func (s *ProductService) GetNextCode(db *gorm.DB) (string, error) {
	var code int
	codeStr := ""
	err := db.Unscoped().Model(&models.Product{}).Select("coalesce(max(code::INTEGER), 1000)").Row().Scan(&code)
	if err != nil {
		return "", err
	}
	code = code + 1
	codeStr = fmt.Sprintf("%d", code)

	return codeStr, nil

}

// save given product into database .
func (s *ProductService) Create(product *models.Product, tenantId int64) (*models.Product, error) {
	tx := schemaHelper.Start(s.DB, tenantId)
	if err := s.createProductInTx(product, tenantId, tx); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	savedProduct, err := s.FindById(uint(product.ID), int(tenantId))
	if err != nil {
		return nil, err
	}
	return savedProduct, nil
}

func (s *ProductService) createProductInTx(product *models.Product, tenantId int64, tx *gorm.DB) error {
	extraAccountService := NewExtraAccountService(tx)
	if strings.Trim(product.Code, " ") == "" {
		code, err := s.GetNextCode(tx)
		if err != nil {
			return err
		}

		product.Code = code

	}
	err := product.Validate()
	if err != nil {
		return err
	}

	err = tx.Model(&models.Product{}).Create(&product).Error
	if err != nil {
		return err
	}

	exType := getExtraAccountType(product)
	extraAccount, err := extraAccountService.CreateByExternalCode(exType,
		product.Code,
		product.Title,
		&commons2.JSONB{"product_id": product.ID},
		uint64(tenantId),
		tx)
	if err != nil {
		return err
	}

	product.ExtraAccountID = extraAccount.ID

	err = tx.Model(&models.Product{}).Where("id=?", product.ID).
		Select("ExtraAccountID").
		Update("ExtraAccountID", extraAccount.ID).Error
	if err != nil {
		return err
	}

	if product.Taxes != nil {
		var taxes []*models.Tax
		for _, tax := range product.Taxes {
			taxes = append(taxes, tax)
		}

		product.Taxes = nil
		err = tx.Model(&product).Association("Taxes").Append(taxes)
		if err != nil {
			return err
		}
		product.Taxes = taxes
	}
	return nil
}

func (s *ProductService) FindByExternalCode(code string, tenantId int64) (*models.Product, error) {

	tx := schemaHelper.Start(s.DB, tenantId)
	product := models.Product{}

	if query := tx.Model(&models.Product{}).Where("external_code=?", code).Scan(&product); query.Error != nil {

		schemaHelper.Rollback(tx)
		return nil, query.Error
	}
	schemaHelper.Rollback(tx)
	return &product, nil
}

// CreateByExternalCode creates new product by given external code
func (s *ProductService) CreateByExternalCode(externalCode string, title string, isService bool, ignoreTax bool, tenantId int64, unitTitle string, bigUnitTitle string, unitRatio float64, db *gorm.DB) (*models.Product, error) {
	var tx *gorm.DB
	var existProduct models.Product

	if db == nil {
		tx = schemaHelper.Start(s.DB, tenantId)
	} else {
		tx = db
	}
	extraAccountService := NewExtraAccountService(tx)

	err := tx.Model(&models.Product{}).Where("code =?", externalCode).Preload("Taxes").Scan(&existProduct).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if existProduct.ID > 0 {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return &existProduct, nil
	}

	product := &models.Product{
		Title:        title,
		IsService:    isService,
		Availability: models.ProductInStock,
		//	Code:         externalCode,
		ExternalCode: externalCode,
	}

	unitService := NewProductUnitService(tx)
	unitTitle = strings.TrimSpace(unitTitle)
	bigUnitTitle = strings.TrimSpace(bigUnitTitle)

	if unitTitle != "" {
		unit, err := unitService.FindByTitleOrCreate(unitTitle, tenantId)

		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}

		product.UnitId = unit.ID

	}

	if bigUnitTitle != "" {

		bigUnit, err := unitService.FindByTitleOrCreate(bigUnitTitle, tenantId)

		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
		product.BigUnitId = bigUnit.ID

		if unitRatio <= 0 {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, errors.New("unitRatio is required for bigUnit")
		}

		product.UnitRatio = unitRatio
	}

	if strings.Trim(product.Code, " ") == "" {
		code, err := s.GetNextCode(tx)
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}

		product.Code = code
	}

	err = product.Validate()
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", err.Error())
		return nil, err
	}

	if product.Code != "" && product.ExternalCode != "" {
		// prevent to create product with repeat code and external code.
		var count int64 = 0
		tx.Model(&models.Product{}).Where("external_code=? AND code=?", product.ExternalCode, product.Code).Count(&count)

		if count > 0 {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, nil
		}
	}

	err = tx.Model(&models.Product{}).Create(&product).Error
	// check response .
	if err != nil {

		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	exType := getExtraAccountType(product)
	extraAccount, err := extraAccountService.CreateByExternalCode(exType,
		product.Code,
		product.Title,
		&commons2.JSONB{"product_id": product.ID},
		uint64(tenantId),
		tx)
	if err != nil {

		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	product.ExtraAccountID = extraAccount.ID

	err = tx.Model(&models.Product{}).Where("id=?", product.ID).
		Select("ExtraAccountID").
		Update("ExtraAccountID", extraAccount.ID).Error
	if err != nil {

		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if ignoreTax != true {
		var defaultTaxes []models.Tax

		err = tx.Model(&models.Tax{}).Where("is_default = true").Scan(&defaultTaxes).Error
		if err != nil {

			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
		if defaultTaxes != nil {
			var taxes []*models.Tax
			for _, tax := range defaultTaxes {
				taxes = append(taxes, &tax)
			}

			product.Taxes = nil
			err = tx.Model(&product).Association("Taxes").Append(taxes)
			if err != nil {

				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}
			product.Taxes = taxes
		}
	}
	if db == nil {
		schemaHelper.Commit(tx)
	}

	savedProduct, _ := s.FindById(uint(product.ID), int(tenantId))

	return savedProduct, nil
}

// This function finds Transactions by given id and returns funded Transaction
func (s *ProductService) FindById(id uint, tenantId int) (*models.Product, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	product := models.Product{}
	err := tx.Where("id=?", id).
		Preload("Taxes").
		Preload("ExtraAccount").
		Preload("Unit").
		Preload("BigUnit").
		Preload("Category").
		Preload("Thumbnail").
		Preload("Gallery").
		Find(&product).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &product, nil
}

// remove Transaction from database by given Transaction id
func (s *ProductService) DeleteById(id uint, tenantId int) error {
	tx := schemaHelper.Start(s.DB, int64(tenantId))

	var product models.Product
	err := tx.Model(&models.Product{}).Find(&product, "id= ?", id).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if product.ID == 0 {
		err = errors.New(error_messages.ProductNotfound)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	var count int64
	err = tx.Model(&models.InvoiceLine{}).Where("product_id= ?", id).Count(&count).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if count > 0 {
		err = errors.New(error_messages.ProductDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	count = 0
	err = tx.Model(&models.InventoryRecord{}).Where("product_id= ?", id).Count(&count).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if count > 0 {
		err = errors.New(error_messages.ProductDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if product.ExtraAccountID > 0 {
		count = 0
		err = tx.Model(&models.Transaction{}).Where("extra_account_id= ?", product.ExtraAccountID).Count(&count).Error
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return err
		}

		if count > 0 {
			err = errors.New(error_messages.ProductDeleteNotAllowed)
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return err
		}
		exaService := NewExtraAccountService(tx)
		err = exaService.DeleteById(product.ExtraAccountID, tenantId, tx)
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return err
		}
	}

	err = tx.Where("id=?", id).Delete(models.Product{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	schemaHelper.Commit(tx)
	return nil
}

// This function returns array of Transactions
func (s *ProductService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering, ignorePagination bool) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:               s.DB,
		TenantId:         tenantId,
		Model:            models.Product{},
		OrderBy:          orderBy,
		Filters:          filters,
		Page:             page,
		PerPage:          perPage,
		PreLoads:         &[]string{"Category", "Thumbnail", "ExtraAccount"},
		IgnorePagination: ignorePagination,
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// update the given Transaction
func (s *ProductService) Update(model *models.Product, tenantId int64) (*models.Product, error) {
	err := model.Validate()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	tx := schemaHelper.Start(s.DB, tenantId)
	var product models.Product
	err = tx.Model(&models.Product{}).Preload("ExtraAccount").Where("id=?", model.ID).Find(&product).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}

	if product.ID == 0 {
		err = errors.New(error_messages.ProductNotfound)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	extraAccountService := NewExtraAccountService(tx)
	if product.ExtraAccountID <= 0 {

		exType := getExtraAccountType(model)

		extraAccount, err := extraAccountService.CreateByExternalCode(exType,
			model.Code,
			model.Title,
			&commons2.JSONB{"product_id": product.ID},
			uint64(tenantId),
			tx)
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
		model.ExtraAccountID = extraAccount.ID
	} else {
		exKey := getExtraAccountType(model)
		var exType models.ExtraAccountType
		err = tx.Model(&models.ExtraAccountType{}).Find(&exType, "key = ?", exKey).Error
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}

		if exType.ID == 0 {
			err = errors.New(error_messages.ExtraAccountTypeNotFound)
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
		code := product.ExtraAccount.Code
		if product.IsService != model.IsService {

			err := tx.Model(&models.ExtraAccount{}).Select("coalesce(max(code), 0)").Where("extra_account_type_id=?", exType.ID).Row().Scan(&code)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}
			code = code + 1
			if code == 1 {
				formatString := fmt.Sprintf("%d%%0%dd", exType.Code, config.ExtraAccountsCodeLength)
				codeStr := fmt.Sprintf(formatString, code)
				code, _ = strconv.Atoi(codeStr)
			}

		}
		err = tx.Model(&models.ExtraAccount{}).Where("id=?", product.ExtraAccountID).
			Select("Name", "ExternalCode", "ExtraAccountTypeId", "Code").
			Updates(&models.ExtraAccount{Name: model.Title, ExternalCode: model.Code, ExtraAccountTypeId: exType.ID, Code: code}).Error
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}

		model.ExtraAccountID = product.ExtraAccountID
	}

	err = tx.Model(&models.Product{}).Where("id=?", model.ID).Select("*").Updates(&model).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}

	err = tx.Model(&product).Association("Taxes").Replace(model.Taxes)
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}

	schemaHelper.Commit(tx)
	return &product, err
}

func getExtraAccountType(product *models.Product) string {
	exType := "inventory"
	if product.IsService {
		exType = "service"
	}
	return exType
}

func (s *ProductService) FastSearch(filter string, categoryId uint64, excludeServices bool, tenantId int64) (*[]models.Product, error) {

	var products []models.Product
	filter = strings.Trim(filter, " ")
	tx := schemaHelper.Start(s.DB, tenantId)

	query := tx.Model(&models.Product{}).
		Preload("Unit").
		Preload("BigUnit").
		Preload("Category").
		Preload("Taxes")

	if strings.Trim(filter, " ") != "" {
		barcodes := pq.StringArray{filter}
		query = query.Where("title like ? or code like ? or ? <@ barcodes", "%"+filter+"%", "%"+filter+"%", barcodes)
	}

	if excludeServices == true {
		query = query.Where(" is_service <> true")
	}

	if categoryId > 0 {
		var categories []uint64
		ancestors := &pq.Int64Array{int64(categoryId)}
		tx.Model(&models.ProductCategory{}).Where("id = ? or  ? <@ ancestors", categoryId, ancestors).Pluck("id", &categories)
		categories = append(categories, categoryId)
		query = query.Where("category_id in (?)", categories)
	}
	err := query.Order("title asc").Find(&products).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)

	return &products, nil
}

// GetExcelReport returns given excel report as a byte array.
func (s *ProductService) GetExcelReport(data *[]models.Product) ([]byte, error) {

	f := excelize.NewFile()
	sheetName := "Sheet1"

	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	cols := [7]string{
		"عنوان کالا",
		"شناسه کالا",
		"کد کالا",
		"شناسه گروه",
		"دسته بندی",
		"شناسه حساب تفصیلی",
		"نوع",
	}

	columns := map[string]interface{}{
		"A1": cols[0],
		"B1": cols[1],
		"C1": cols[2],
		"D1": cols[3],
		"E1": cols[4],
		"F1": cols[5],
		"G1": cols[6],
	}

	style, err := f.NewStyle(config.ExcelReportHeaderStyle)
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "G1", style)
	}

	for k, v := range columns {
		f.SetCellValue(sheetName, k, v)
	}

	i := 1
	for _, product := range *data {

		i++
		categoryName := ""

		if product.Category != nil {

			categoryName = product.Category.Name
		}

		productType := "کالا"
		if product.IsService {
			productType = "خدمات"
		}

		result := map[string]interface{}{
			fmt.Sprintf("A%d", i): product.Title,
			fmt.Sprintf("B%d", i): product.ID,
			fmt.Sprintf("C%d", i): product.Code,
			fmt.Sprintf("D%d", i): product.CategoryId,
			fmt.Sprintf("E%d", i): categoryName,
			fmt.Sprintf("F%d", i): product.ExtraAccountID,
			fmt.Sprintf("G%d", i): productType,
		}

		for k, v := range result {
			f.SetCellValue(sheetName, k, v)
		}
	}

	utils.SetExcelCellWidth(f, sheetName)

	buffer, err := f.WriteToBuffer()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	return buffer.Bytes(), nil
}

func (s *ProductService) CreateByExcelFile(fileInput *multipart.FileHeader, tenantId int64) error {

	if fileInput == nil {

		return errors.New(error_messages.FileIsEmpty)
	}

	src, err := fileInput.Open()
	defer src.Close()

	if err != nil {
		utils.Log("error", err.Error)
		return err
	}

	xlx, err := excelize.OpenReader(src)
	if err != nil {
		utils.Log("error", err.Error)
		return err
	}

	if xlx == nil {
		err = errors.New(error_messages.ExcelFileIsNull)
		utils.Log("error", err.Error())
		return err
	}

	sheetList := xlx.GetSheetList()

	if len(sheetList) > 0 {
		sheet := sheetList[0]

		rows, err := xlx.Rows(sheet)
		i := -1
		if err != nil {
			utils.Log("error", err.Error())
			return err
		}

		for rows.Next() {
			i++
			row, _ := rows.Columns()

			// ignore to read title records
			if i > 0 {

				productTitle := row[0]
				externalCode := row[1]
				isService, err := strconv.ParseBool(row[2])
				if err != nil {
					utils.Log("error", err.Error())
					err = errors.New(fmt.Sprintf("مشکل در فرمت ستون <سرویس است؟> در خط %d", i))
					return err
				}

				ignoreTax, err := strconv.ParseBool(row[3])
				if err != nil {
					utils.Log("error", err.Error())
					err = errors.New(fmt.Sprintf("مشکل در فرمت ستون بدون مالیات در خط %d", i))
					return err
				}

				unitTitle := row[4]
				bigUnitTitle := ""

				//if len(row) >= 6 {
				//	bigUnitTitle = row[5]
				//}

				var unitRatio float64 = 0

				if len(row) >= 7 {
					if strings.TrimSpace(row[6]) != "" {
						ratio, err := strconv.ParseFloat(row[6], 64)

						if err != nil {
							utils.Log("error", err.Error())

							err = errors.New(fmt.Sprintf("مشکل در فرمت ستون ضریب تبدیل در خط %d", i))
							return err
						}
						bigUnitTitle = row[5]
						unitRatio = ratio
					}
				}

				product, err := s.FindByExternalCode(externalCode, tenantId)
				if err != nil {
					utils.Log("error", err.Error())
					return err
				}

				if product == nil || (product != nil && product.ID == 0) {
					_, err = s.CreateByExternalCode(externalCode, productTitle, isService, ignoreTax, tenantId, unitTitle, bigUnitTitle, unitRatio, nil)

					if err != nil {
						utils.Log("error", err.Error())
						return err
					}
				}
			}

		}

	} else {
		err = errors.New(error_messages.ExcelFileIsNull)
		utils.Log("error", err.Error())
		return err
	}
	return nil
}
