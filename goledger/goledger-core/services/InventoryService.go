package services

import (
	"errors"
	"fmt"
	"github.com/360EntSecGroup-Skylar/excelize/v2"
	"goledger/commons"
	"goledger/config"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
	"time"
)

type InventoryService struct {
	DB *gorm.DB
}

func NewInventoryService(db *gorm.DB) *InventoryService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp

		}
	}
	return &InventoryService{DB: db}
}

// save given product into database .
func (s *InventoryService) Create(sheet *models.InventorySheet, tenantId int64, db *gorm.DB, ignoreJournal bool, resetInventory bool) (*models.InventorySheet, error) {

	if sheet == nil || sheet.Records == nil || len(sheet.Records) == 0 {
		err := errors.New(error_messages.InventorySheetIsEmpty)
		utils.Log("error", err.Error())
		return nil, err
	}

	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(s.DB, tenantId)
	} else {
		tx = db
		sheet.IsAutomatic = true
	}

	//journalService := NewJournalService(s.DB)
	sheetTypeService := NewInventorySheetTypeService(tx)

	sheet.TenantId = tenantId
	sheet.CostAmount = 0

	config, err := sheetTypeService.FindById(uint(sheet.SheetTypeId), int(tenantId))
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if config == nil {
		err = errors.New(error_messages.NullInventoryType)
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if sheet.Records != nil && len(sheet.Records) > 0 {
		for _, record := range sheet.Records {
			record.InventoryEffect = sheet.InventoryEffect
			record.WarehouseId = sheet.WarehouseId
			record.DateTime = sheet.DateTime
			record.BookId = sheet.BookId
			err := record.FetchProductAndQuantity(config, tx, resetInventory)
			if err != nil {
				utils.Log("error", err)
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}
			sheet.CostAmount += record.CostAmount

			if record.Product.IsService {
				err = errors.New(error_messages.InventoryInvalidProductType)
				utils.Log("error", err)
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}

			countCalculatedAfter := int64(0)

			prior := tx.Model(&models.InventoryRecord{}).
				Where("cost_calculated = true and product_id= ? and book_id = ? and date_time >= ?", record.ProductId, sheet.BookId, sheet.DateTime)
			if ignoreJournal && config.Category == models.InventorySheetTypeOpening && sheet.JournalId != 0 {
				ownOpeningSheets := tx.Model(&models.InventorySheet{}).Select("id").
					Where("journal_id = ? AND sheet_type_id = ?", sheet.JournalId, sheet.SheetTypeId)
				prior = prior.Where("inventory_sheet_id NOT IN (?)", ownOpeningSheets)
			}
			err = prior.Count(&countCalculatedAfter).Error
			if err != nil {
				utils.Log("error", err)
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}

			if countCalculatedAfter > 0 {
				err = errors.New(error_messages.HasCostCalculationCreateInventoryNotAllowed)
				utils.Log("error", err)
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}

			//if (record.Inventory) < 0 {
			//	err = errors.New(error_messages.InsufficientInventory)
			//	utils.Log("error", err)
			//	if db == nil {
			//		schemaHelper.Rollback(tx)
			//	}
			//	return nil, err
			//}

			//newInventory := record.Quantity * float64(record.InventoryEffect)
			//	updateInventoryQuery := "UPDATE products SET inventory= inventory + ? WHERE id =? and is_service=false"
			//	if resetInventory == true {
			updateInventoryQuery := "UPDATE products SET inventory= ? WHERE id =? and is_service=false"
			//	}

			err = tx.Exec(updateInventoryQuery, record.Inventory, record.ProductId).Error
			if err != nil {
				utils.Log("error", err)
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}

		}
	}

	err = tx.Model(&models.InventorySheet{}).Create(sheet).Error
	// check response .
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	//if config.InsertJournal && !ignoreJournal {
	//	err, journal := makeInventoryJournal(sheet, config)
	//	if err != nil {
	//		if err != nil {
	//			utils.Log("error", err.Error())
	//			if db == nil {
	//				schemaHelper.Rollback(tx)
	//			}
	//			return nil, err
	//		}
	//	}
	//
	//	if journal != nil && journal.Transactions != nil && len(journal.Transactions) > 0 {
	//
	//		journal, err = journalService.CreateByExternalCode(*journal, tx)
	//		if err != nil {
	//			utils.Log("error", err.Error())
	//			if db == nil {
	//				schemaHelper.Rollback(tx)
	//			}
	//			return nil, err
	//		}
	//
	//		sheet.JournalId = journal.ID
	//	}
	//}

	err = tx.Model(sheet).Select("JournalId").Updates(&models.InventorySheet{JournalId: sheet.JournalId}).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if db == nil {
		schemaHelper.Commit(tx)
	}

	return sheet, err
}

// This function finds Transactions by given id and returns funded Transaction
func (s *InventoryService) FindById(id uint, tenantId int) (*models.InventorySheet, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	sheet := models.InventorySheet{}
	err := tx.Where("id=?", id).Preload(clause.Associations).Preload("Records.Product").
		Preload("Records.Unit").
		Preload("Records.BigUnit").
		Preload("Records.Product.Unit").
		Preload("Records.Product.BigUnit").
		Find(&sheet).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &sheet, nil
}

// remove Transaction from database by given Transaction id
func (s *InventoryService) DeleteById(id uint64, tenantId int64, db *gorm.DB) error {

	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(s.DB, tenantId)
	} else {
		tx = db
	}
	var sheet models.InventorySheet
	err := tx.Model(&models.InventorySheet{}).Preload("Records").Where("id=?", id).Find(&sheet).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}
	if sheet.ID <= 0 {
		err = errors.New(error_messages.InventorySheetNotfound)
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	if sheet.IsAutomatic == true && db == nil {
		err = errors.New(error_messages.AutomaticInventorySheetUpdateOrDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if sheet.JournalId > 0 && db == nil {
		err = errors.New(error_messages.AcceptedInventorySheetUpdateOrDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	err = tx.Where("inventory_sheet_id=?", id).Delete(models.InventoryRecord{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	err = tx.Where("id=?", id).Delete(models.InventorySheet{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	//delete related journal if exists
	if sheet.JournalId > 0 {
		if err = ensureJournalMutable(tx, sheet.JournalId); err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return err
		}
		err = tx.Where("id =?", sheet.JournalId).Delete(&models.Journal{}).Error
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", err.Error())
			return err
		}
		err = tx.Where("journal_id =?", sheet.JournalId).Delete(&models.Transaction{}).Error
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", err.Error())
			return err
		}
	}

	if sheet.Records != nil && len(sheet.Records) > 0 {
		for _, record := range sheet.Records {
			err := tx.Exec("UPDATE products SET inventory= inventory - ? WHERE id =? and is_service=false", record.Quantity*float64(record.InventoryEffect), record.ProductId).Error
			if err != nil {
				utils.Log("error", err)
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return err
			}
		}
	}

	if db == nil {
		schemaHelper.Commit(tx)
	}
	return nil
}

// This function returns array of Transactions
func (s *InventoryService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering, ignorePagination bool) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:               s.DB,
		TenantId:         tenantId,
		Model:            models.InventorySheet{},
		OrderBy:          orderBy,
		Filters:          filters,
		Page:             page,
		PerPage:          perPage,
		PreLoads:         &[]string{"Person", "Warehouse", "SheetType"},
		IgnorePagination: ignorePagination,
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// update the given Transaction
func (s *InventoryService) Update(model *models.InventorySheet, tenantId int64, db *gorm.DB, ignoreJournal bool) (*models.InventorySheet, error) {

	if model == nil || model.Records == nil || len(model.Records) == 0 {
		err := errors.New(error_messages.InventorySheetIsEmpty)
		utils.Log("error", err.Error())
		return nil, err
	}

	//journalService := NewJournalService(s.DB)
	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(s.DB, tenantId)
	} else {
		tx = db
		model.IsAutomatic = true
	}
	model.TenantId = tenantId

	var sheet models.InventorySheet
	err := tx.Model(&models.InventorySheet{}).Where("id=?", model.ID).
		Preload("Records").
		//Preload("Records.Product").
		Preload("Person").
		Preload("SheetType").
		Find(&sheet).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if sheet.ID <= 0 {
		err = errors.New(error_messages.InventorySheetNotfound)
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if sheet.IsAutomatic == true && db == nil {
		err = errors.New(error_messages.AutomaticInventorySheetUpdateOrDeleteNotAllowed)
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if sheet.JournalId > 0 {
		err = errors.New(error_messages.AcceptedInventorySheetUpdateOrDeleteNotAllowed)
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if sheet.SheetType == nil {
		err = errors.New(error_messages.NullInventoryType)
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	err = tx.Model(&models.InventorySheet{}).Select("PersonId", "DateTime", "Description", "RefMemo", "BookId", "SheetTypeId", "InventoryEffect", "InvoiceId", "WarehouseId").Where("id=?", sheet.ID).Updates(models.InventorySheet{
		PersonId:        model.PersonId,
		DateTime:        model.DateTime,
		Description:     model.Description,
		RefMemo:         model.RefMemo,
		BookId:          model.BookId,
		SheetTypeId:     model.SheetTypeId,
		InventoryEffect: model.InventoryEffect,
		InvoiceId:       model.InvoiceId,
		WarehouseId:     model.WarehouseId,
	}).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", err)
		return nil, err
	}

	var deleteList []*models.InventoryRecord
	var updateMap map[*models.InventoryRecord]*models.InventoryRecord
	updateMap = make(map[*models.InventoryRecord]*models.InventoryRecord)

	var insertList []*models.InventoryRecord

	model.CostAmount = 0

	for _, modelRecord := range model.Records {

		err := modelRecord.FetchProductAndQuantity(sheet.SheetType, tx, false)
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
		modelRecord.InventoryEffect = model.InventoryEffect
		modelRecord.WarehouseId = model.WarehouseId
		modelRecord.DateTime = model.DateTime
		modelRecord.BookId = model.BookId

		model.CostAmount += modelRecord.CostAmount

		if modelRecord.ID == 0 {
			modelRecord.InventorySheetId = sheet.ID
			insertList = append(insertList, modelRecord)
		}

	}
	for _, record := range sheet.Records {
		var exists *models.InventoryRecord

		for _, modelRecord := range model.Records {
			if modelRecord.ID > 0 && modelRecord.ID == record.ID {
				exists = modelRecord
				break
			}
		}

		if exists != nil {
			exists.ID = record.ID
			updateMap[record] = exists
		} else {
			deleteList = append(deleteList, record)
		}
	}

	for _, dl := range deleteList {
		err = tx.Where("inventory_sheet_id=? and id=?", sheet.ID, dl.ID).Delete(models.InventoryRecord{}).Error
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
		err := tx.Exec("UPDATE products SET inventory= inventory - ? WHERE id =? and is_service=false", dl.Quantity*float64(dl.InventoryEffect), dl.ProductId).Error
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
	}

	for org, upd := range updateMap {
		err = tx.Model(&models.InventoryRecord{}).Where("inventory_sheet_id=? and id =?", sheet.ID, upd.ID).Select("*").Updates(upd).Error
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}

		if upd.Product.IsService {
			err = errors.New(error_messages.InventoryInvalidProductType)
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}

		newInventory := (upd.Quantity * float64(upd.InventoryEffect)) - (org.Quantity * float64(org.InventoryEffect))
		if (upd.Product.Inventory + newInventory) < 0 {
			err = errors.New(error_messages.InsufficientInventory)
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}

		upd.Inventory = upd.Product.Inventory + newInventory

		err := tx.Exec("UPDATE products SET inventory= inventory + ? WHERE id =? and is_service=false", newInventory, upd.ProductId).Error
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
	}

	for _, ins := range insertList {
		err = tx.Model(models.InventoryRecord{}).Create(ins).Error
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
		if ins.Product.IsService {
			err = errors.New(error_messages.InventoryInvalidProductType)
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}

		newInventory := ins.Quantity * float64(ins.InventoryEffect)
		if (ins.Product.Inventory + newInventory) < 0 {
			err = errors.New(error_messages.InsufficientInventory)
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}

		ins.Inventory = ins.Product.Inventory + newInventory

		err := tx.Exec("UPDATE products SET inventory= inventory + ? WHERE id =? and is_service=false", newInventory, ins.ProductId).Error
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}

	}

	//if sheet.SheetType.InsertJournal == true && !ignoreJournal {
	//	model.JournalId = sheet.JournalId
	//	err, journal := makeInventoryJournal(model, sheet.SheetType)
	//	if err != nil {
	//		utils.Log("error", err.Error())
	//		if db == nil {
	//			schemaHelper.Rollback(tx)
	//		}
	//		return nil, err
	//	}
	//
	//	if journal != nil && journal.Transactions != nil && len(journal.Transactions) > 0 {
	//		if sheet.JournalId > 0 {
	//			journal, err = journalService.UpdateByCode(journal, tx)
	//		} else {
	//			journal, err = journalService.CreateByExternalCode(*journal, tx)
	//
	//		}
	//		if err != nil {
	//			if db == nil {
	//				schemaHelper.Rollback(tx)
	//			}
	//			utils.Log("error", err.Error())
	//			return nil, err
	//		}
	//		model.JournalId = journal.ID
	//	}
	//} else {
	//	if sheet.JournalId > 0 {
	//		err = tx.Where("id =?", sheet.JournalId).Delete(&models.Journal{}).Error
	//		if err != nil {
	//			if db == nil {
	//				schemaHelper.Rollback(tx)
	//			}
	//			utils.Log("error", err.Error())
	//			return nil, err
	//		}
	//		err = tx.Where("journal_id =?", sheet.JournalId).Delete(&models.Transaction{}).Error
	//		if err != nil {
	//			if db == nil {
	//				schemaHelper.Rollback(tx)
	//			}
	//			utils.Log("error", err.Error())
	//			return nil, err
	//		}
	//	}
	//	model.JournalId = 0
	//}

	//err = tx.Model(&models.InventorySheet{}).Where("id = ?", sheet.ID).Select("CostAmount", "JournalId").Updates(&models.InventorySheet{CostAmount: model.CostAmount, JournalId: model.JournalId}).Error
	//if err != nil {
	//	utils.Log("error", err)
	//	if db == nil {
	//		schemaHelper.Rollback(tx)
	//	}
	//	return nil, err
	//}

	if db == nil {
		schemaHelper.Commit(tx)
	}
	return model, nil
}

func (s *InventoryService) GetRecords(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:       s.DB,
		TenantId: tenantId,
		Model:    models.InventoryRecord{},
		OrderBy:  orderBy,
		Filters:  filters,
		Page:     page,
		PerPage:  perPage,
		PreLoads: &[]string{"Product", "Warehouse", "Unit", "BigUnit", "inventory", "inventory.SheetType"},
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

func (s *InventoryService) AggregateReport(model dtos.AggregateReportInputDto, ignorePagination bool) commons.ResultSet {
	resultSet := commons.ResultSet{}
	var p = commons.Pagination{}
	var total int64
	var data dtos.AggregateReportDto

	tx := schemaHelper.Start(s.DB, model.TenantId)

	queryStr := `select p.id as product_id, p.code as product_code , p.title as product_title, u.name as unit_name , w.name as warehouse_name
				 ,COALESCE(SUM (  CASE r.inventory_effect
									   WHEN 1 THEN r.quantity 
									   WHEN -1 THEN 0
								   END ),0) AS sum_in
				,COALESCE(SUM (  CASE r.inventory_effect
									   WHEN -1 THEN r.quantity 
									   WHEN 1 THEN 0
								   END ),0) AS sum_out
			   ,COALESCE(SUM (  CASE r.inventory_effect
									   WHEN 1 THEN r.amount 
									   WHEN -1 THEN 0
								   END ),0) AS amount_in
			   ,COALESCE(SUM (  CASE r.inventory_effect
									   WHEN -1 THEN r.amount 
									   WHEN 1 THEN 0
								   END ),0) AS amount_out 
					   
				from "products" p
				full join  "inventory_records" r on p.id = r.product_id
				 left join "warehouses" w on w.id = r.warehouse_id
                 left join "product_units" u on u.id = p.unit_id
				
				`
	whereQuery := " where r.deleted_at IS NULL and p.deleted_at IS NULL and r.book_id = @BookId "
	countQuery := ` select count(p.id) as count from "products" p 
					full join  "inventory_records" r on p.id = r.product_id
					 left join "warehouses" w on w.id = r.warehouse_id
					 left join "product_units" u on u.id = p.unit_id `
	groupQuery := "group by p.id, p.code, p.title, u.name, w.name order by p.title "
	pageQuery := "offset 0 limit 1"

	if model.FromDate != nil && model.ToDate != nil {
		whereQuery += " and r.date_time::date >= @FromDate and r.date_time::date <= @ToDate "
	}

	if model.ProductId > 0 {
		whereQuery += " and p.id = @ProductId "
	}

	if model.WarehouseId > 0 {
		whereQuery += " and w.id = @WarehouseId "
	}

	err := tx.Raw(fmt.Sprintf("%s %s %s", countQuery, whereQuery, groupQuery), model).Row().Scan(&total)
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		resultSet.Data = nil
		return resultSet
	}
	var pagination = p.Paginate(uint(total), model.PerPage, model.Page)

	if model.Page > 0 && model.PerPage > 0 {
		pageQuery = fmt.Sprintf(" offset %d limit %d", pagination.GetOffset(), pagination.PerPage)
	}

	if ignorePagination {
		pageQuery = ""
	}

	err = tx.Raw(fmt.Sprintf("%s %s %s %s", queryStr, whereQuery, groupQuery, pageQuery), model).Scan(&data).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		resultSet.Data = nil
		return resultSet
	}
	schemaHelper.Commit(tx)

	resultSet.Data = &data
	resultSet.Pagination = pagination
	resultSet.Filters = nil
	resultSet.OrderBy = nil
	return resultSet
}

func (s *InventoryService) ProductCardexReport(model dtos.ProductCardexReportInputDto) (*commons.ResultSet, error) {

	var result dtos.ProductCardexOutputDto
	resultSet := commons.ResultSet{}
	var filters []commons.Filtering
	tx := schemaHelper.Start(s.DB, model.TenantId)
	queryStr := `select p.id as product_id, p.code as product_code, p.title as product_title, r.date_time as date_time, 
                r.inventory_sheet_id as sheet_id, s.invoice_id as invoice_id, round(r.cost_unit_amount, 0) as cost_amount_unit,
				r.cost_calculated as cost_calculated, 
				round(r.cost_amount, 0) as cost_amount, st.title as sheet_name,  st.effect as sheet_effect, r.quantity as quantity , 
                u.name as unit_name, r.amount as amount, w.name as warehouse_name , r.description as description
				from "inventory_records" r 
				left join "inventory_sheets"  s on s.id = r.inventory_sheet_id
				left join "inventory_sheet_types" st on st.id = s.sheet_type_id
				left join "products" p on p.id = r.product_id
				left join "product_units" u  on u.id = r.unit_id
				left join "warehouses" w on w.id = r.warehouse_id
				where  r.deleted_at is null and r.book_id= @BookId and p.deleted_at is null and  p.code is not null `
	countQueryStr := `select count(*)
						from "inventory_records" r
						where r.deleted_at is null and r.book_id= @BookId `

	quantityQuery := `select 
				 COALESCE(SUM (  CASE r.inventory_effect
									   WHEN 1 THEN r.quantity 
									   WHEN -1 THEN 0
								   END ),0) AS sum_in
				,COALESCE(SUM (  CASE r.inventory_effect
									   WHEN -1 THEN r.quantity 
									   WHEN 1 THEN 0
								   END ),0) AS sum_out
				,COALESCE(SUM (  CASE r.inventory_effect
									   WHEN 1 THEN r.amount 
									   WHEN -1 THEN 0
								   END ),0) AS amount_in
				,COALESCE(SUM (  CASE r.inventory_effect
									   WHEN -1 THEN r.amount 
									   WHEN 1 THEN 0
								   END ),0) AS amount_out 
				
				from  "products" p
				full join  "inventory_records" r on p.id = r.product_id
				where r.deleted_at is null and r.book_id= @BookId `

	if model.PersonId > 0 {
		queryStr += " and r.person_id = @PersonId "
		countQueryStr += " and r.person_id = @PersonId "
		quantityQuery += " and r.person_id = @PersonId "
		filters = append(filters, commons.Filtering{FieldName: "person_id", Value: model.PersonId, Operator: "eq"})
	}

	if model.ProductId > 0 {
		queryStr += " and p.id = @ProductId "
		countQueryStr += "  and r.product_id = @ProductId "
		quantityQuery += " and r.product_id = @ProductId "
		filters = append(filters, commons.Filtering{FieldName: "product_id", Value: model.ProductId, Operator: "eq"})
	}

	if model.WarehouseId > 0 {
		queryStr += " and r.warehouse_id = @WarehouseId "
		countQueryStr += " and  r.warehouse_id = @WarehouseId "
		quantityQuery += " and  r.warehouse_id = @WarehouseId "
		filters = append(filters, commons.Filtering{FieldName: "warehouse_id", Value: model.WarehouseId, Operator: "eq"})
	}

	if model.FromDate != nil && model.ToDate != nil {
		queryStr += " and r.date_time::date >= @FromDate and r.date_time::date <= @ToDate"
		countQueryStr += " and r.date_time::date >= @FromDate and r.date_time::date <= @ToDate"
		filters = append(filters, commons.Filtering{FieldName: "date_time", Value: []*time.Time{model.FromDate, model.ToDate}, Operator: "bt"})
	}

	if strings.Trim(model.Description, " ") != "" {
		queryStr += fmt.Sprintf(" and r.description like '%%%s%%'", model.Description)
		countQueryStr += fmt.Sprintf(" and r.description like '%%%s%%'", model.Description)
		filters = append(filters, commons.Filtering{FieldName: "description", Value: model.Description, Operator: "cn"})
	}

	var p = commons.Pagination{}
	var total int64
	err := tx.Raw(countQueryStr, model).Scan(&total).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var pagination = p.Paginate(uint(total), uint(model.PerPage), uint(model.Page))
	queryStr += ` order by r.date_time desc, s.id desc `
	if model.IgnorePagination == false {
		queryStr += fmt.Sprintf(" LIMIT %d OFFSET %d ", pagination.PerPage, pagination.GetOffset())
	}

	var totalObject dtos.ProductCardexTotalDto
	err = tx.Raw(quantityQuery, model).Find(&totalObject).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	result.Total = totalObject

	resultSet.Pagination = &p
	resultSet.Filters = &filters

	var records []dtos.ProductCardexOutputLineDto
	err = tx.Raw(queryStr, model).Scan(&records).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	} else {
		schemaHelper.Commit(tx)
		result.Records = records
		resultSet.Data = result
		return &resultSet, nil
	}
}

func (s *InventoryService) CalculateCostAmounts(tenantId int64, bookId int64, productId int64, db *gorm.DB) []error {
	var errorList []error

	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(s.DB, tenantId)
	} else {
		tx = db
	}

	var records []models.InventoryRecord
	err := tx.Model(&models.InventoryRecord{}).
		//	Joins("left join inventory_sheets i on i.id = inventory_records.id").
		//Joins("left join inventory_sheet_types t on t.id = i.sheet_type_id").
		Where("(inventory_records.cost_calculated = false or inventory_records.cost_calculated  is null) and inventory_records.book_id=? and inventory_records.product_id=?", bookId, productId).
		Order("inventory_records.date_time asc,inventory_records.inventory_sheet_id, inventory_records.id").
		Scan(&records).Error
	if err != nil {
		errorList = append(errorList, err)
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return errorList
	}

	if len(records) == 0 {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil
	}

	var baseRecord models.InventoryRecord
	var baseUnitCostAmount float64
	var baseInventory float64

	err = tx.Model(&models.InventoryRecord{}).
		Joins("left join inventory_sheets i on i.id = inventory_records.id").
		Where("inventory_records.cost_calculated = true and inventory_records.book_id=? and inventory_records.product_id=? ", bookId, productId).
		Order("inventory_records.date_time desc,inventory_records.inventory_sheet_id desc, inventory_records.id desc").
		Limit(1).Scan(&baseRecord).Error
	if err != nil {
		errorList = append(errorList, err)
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return errorList
	}
	if baseRecord.ID > 0 {
		baseUnitCostAmount = baseRecord.CostUnitAmount
		baseInventory = baseRecord.Inventory
	} else {
		baseUnitCostAmount = 0
		baseInventory = 0
	}

	for _, record := range records {
		if record.InventoryEffect == models.InventoryEffectIncrease && record.UnitAmount > 0 && record.Quantity > 0 {
			record.CostUnitAmount = ((baseUnitCostAmount * baseInventory) + (record.UnitAmount * record.Quantity)) / (baseInventory + record.Quantity)
			record.CostAmount = record.CostUnitAmount * record.Quantity
		} else {
			record.CostUnitAmount = baseUnitCostAmount
			record.CostAmount = baseUnitCostAmount * record.Quantity
		}
		record.Inventory = baseInventory + (float64(record.InventoryEffect) * record.Quantity)

		if record.Inventory < 0 {
			err = errors.New(error_messages.InsufficientInventory)
			errorList = append(errorList, err)
		}
		record.CostCalculated = true
		err = tx.Model(&models.InventoryRecord{}).
			Where("id=?", record.ID).
			Select("CostAmount", "Inventory", "CostUnitAmount", "CostCalculated").
			Updates(&map[string]interface{}{
				"cost_amount":      record.CostAmount,
				"cost_unit_amount": record.CostUnitAmount,
				"inventory":        record.Inventory,
				"cost_calculated":  true}).Error
		if err != nil {
			errorList = append(errorList, err)
		}
		baseUnitCostAmount = record.CostUnitAmount
		baseInventory = record.Inventory
		now := time.Now()
		err = tx.Model(&models.Product{}).Where("id = ?", record.ProductId).
			Select("LastCostCalculation", "Inventory").
			Updates(&map[string]interface{}{"last_cost_calculation": &now, "inventory": record.Inventory}).Error
		if err != nil {
			errorList = append(errorList, err)
		}
	}

	if errorList == nil || len(errorList) == 0 {
		if db == nil {
			schemaHelper.Commit(tx)
		}
		return nil
	} else {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return errorList
	}
}

func (s *InventoryService) GenerateJournals(tenantId int64, bookId int64) []error {

	var errorList []error
	tx := schemaHelper.Start(s.DB, tenantId)
	var productIds []int64
	err := tx.Model(&models.Product{}).Select("id").Where("is_service != true").Scan(&productIds).Error
	if err != nil {
		errorList = append(errorList, err)
	}
	if productIds != nil && len(productIds) > 0 {
		for _, productId := range productIds {
			errs := s.CalculateCostAmounts(tenantId, bookId, productId, tx)
			if errs != nil && len(errs) > 0 {
				for _, err := range errs {
					errorList = append(errorList, err)
				}
			}
		}
	}

	if errorList == nil || len(errorList) == 0 {
		schemaHelper.Commit(tx)
		tx = schemaHelper.Start(s.DB, tenantId)
		journalService := NewJournalService(tx)
		var sheets []models.InventorySheet

		err = tx.Model(&models.InventorySheet{}).
			Where("journal_id = 0  and book_id=?", bookId).
			Preload("SheetType").
			Preload("Person").
			Preload("Records.Product.ExtraAccount").
			Find(&sheets).Error
		if err != nil {
			errorList = append(errorList, err)
		} else {
			for _, sheet := range sheets {
				sheet.TenantId = tenantId
				sheet.CostAmount = 0
				for _, r := range sheet.Records {
					sheet.CostAmount += r.CostAmount
				}
				sheet.CostAmount = utils.RoundAmount(sheet.CostAmount)

				if sheet.SheetType.InsertJournal {
					err, journal := makeInventoryJournal(&sheet, sheet.SheetType)
					if err != nil {
						if err != nil {
							errorList = append(errorList, err)
						}
					} else {

						if journal != nil && journal.Transactions != nil && len(journal.Transactions) > 0 {
							journal, err = journalService.CreateByExternalCode(*journal, tx)
							if err != nil {
								if err != nil {
									errorList = append(errorList, err)
								}
							} else {
								//sheet.JournalId = journal.ID
								err = tx.Model(&models.InventorySheet{}).
									Where("id=?", sheet.ID).
									Select("JournalId", "CostAmount").
									Updates(&map[string]interface{}{"journal_id": journal.ID, "cost_amount": sheet.CostAmount}).Error
								if err != nil {
									errorList = append(errorList, err)
								}
							}
						}
					}
				} else {
					err = tx.Model(&models.InventorySheet{}).
						Where("id=?", sheet.ID).
						Select("CostAmount").
						Update("cost_amount", sheet.CostAmount).Error
					if err != nil {
						errorList = append(errorList, err)
					}
				}
			}
		}

		if errorList == nil || len(errorList) == 0 {
			schemaHelper.Commit(tx)
			return nil
		} else {
			schemaHelper.Rollback(tx)
			return errorList
		}
	} else {
		schemaHelper.Rollback(tx)
		return errorList
	}
}

func (s *InventoryService) GetAggregateExcelReport(data *dtos.AggregateReportDto) ([]byte, error) {

	f := excelize.NewFile()
	sheetName := "Sheet1"

	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	cols := [8]string{
		"شناسه کالا",
		"کد کالا",
		"کالا",
		"انبار",
		"واحد",
		"ورود",
		"خروج",
		"مانده",
	}

	columns := map[string]interface{}{
		"A1": cols[0],
		"B1": cols[1],
		"C1": cols[2],
		"D1": cols[3],
		"E1": cols[4],
		"F1": cols[5],
		"G1": cols[6],
		"H1": cols[7],
	}

	style, err := f.NewStyle(config.ExcelReportHeaderStyle)
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "H1", style)
	}

	for k, v := range columns {
		f.SetCellValue(sheetName, k, v)
	}

	i := 1
	for _, report := range *data {
		i++

		result := map[string]interface{}{
			fmt.Sprintf("A%d", i): report.ProductId,
			fmt.Sprintf("B%d", i): report.ProductCode,
			fmt.Sprintf("C%d", i): report.ProductTitle,
			fmt.Sprintf("D%d", i): report.WarehouseName,
			fmt.Sprintf("E%d", i): report.UnitName,
			fmt.Sprintf("F%d", i): report.SumIn,
			fmt.Sprintf("G%d", i): report.SumOut,
			fmt.Sprintf("H%d", i): report.SumIn - report.SumOut,
		}

		for k, v := range result {
			f.SetCellValue(sheetName, k, v)
		}
	}

	utils.SetExcelCellWidth(f, sheetName)

	buffer, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil

}

func makeInventoryJournal(sheet *models.InventorySheet, config *models.InventorySheetType) (error, *models.Journal) {

	if sheet == nil || sheet.Records == nil || len(sheet.Records) == 0 {
		err := errors.New(error_messages.EmptyInventorySheet)
		return err, nil
	}

	if config == nil {
		err := errors.New(error_messages.NullInventoryType)
		return err, nil
	}

	if sheet.InventoryEffect != config.Effect {
		err := errors.New(error_messages.IncompatibleSheetType)
		return err, nil
	}
	for _, record := range sheet.Records {
		if record == nil || record.Product == nil {
			return errors.New(error_messages.ProductNotfound), nil
		}
		if record.CostAmount > 0 && record.Product.ExtraAccountID > 0 && record.Product.ExtraAccount == nil {
			return errors.New(error_messages.ExtraAccountNotFound), nil
		}
	}

	//if sheet.CostAmount <= 0 {
	//	//err := errors.New(error_messages.InventorySheetZeroCostAmount)
	//	utils.Log("warning", error_messages.InventorySheetZeroCostAmount)
	//	return nil, nil
	//}
	journal := &models.Journal{
		IsAutomatic: true,
		BookID:      sheet.BookId,
		Approved:    true,
		Datetime:    sheet.DateTime,
		Memo:        sheet.Description,
		RefId:       sheet.ID,
	}
	journal.TenantId = sheet.TenantId
	journal.ID = sheet.JournalId
	journal.Status = enums.JournalStatuses().PENDING
	journal.Type = enums.JournalTypes().NormalJournal

	pendingAmount := float64(0)
	sheet.CostAmount = 0
	for _, r := range sheet.Records {
		debitTnx := &models.Transaction{}
		creditTnx := &models.Transaction{}
		roundedCostAmount := utils.RoundAmount(r.CostAmount)
		if roundedCostAmount > 0 {
			sheet.CostAmount += roundedCostAmount
			if r.Product.ExtraAccountID > 0 {
				//debit
				debitTnx.DefaultAccountID = config.DebitAccountCode
				debitTnx.Debit = roundedCostAmount
				debitTnx.TenantId = sheet.TenantId
				debitTnx.ExtraAccountID = uint64(r.Product.ExtraAccount.Code)

				//debitTnx.ExtraAccountID = sheet.PersonId
				debitTnx.Memo = fmt.Sprintf("برگه انبار شماره %d برای کالا: %s- %s", sheet.ID, r.Product.Code, r.Product.Title)
				journal.Transactions = append(journal.Transactions, debitTnx)

				//credit
				creditTnx.DefaultAccountID = config.CreditAccountCode
				creditTnx.Credit = roundedCostAmount
				creditTnx.TenantId = sheet.TenantId
				creditTnx.ExtraAccountID = uint64(r.Product.ExtraAccount.Code)
				//debitTnx.ExtraAccountID = sheet.PersonId
				creditTnx.Memo = fmt.Sprintf("برگه انبار شماره %d برای کالا: %s- %s", sheet.ID, r.Product.Code, r.Product.Title)
				journal.Transactions = append(journal.Transactions, creditTnx)
			} else {
				pendingAmount += r.CostAmount
			}
		}
	}

	roundedPendingAmount := utils.RoundAmount(pendingAmount)
	if roundedPendingAmount > 0 {
		debitTnx := &models.Transaction{}
		creditTnx := &models.Transaction{}
		//debit
		debitTnx.DefaultAccountID = config.DebitAccountCode
		debitTnx.Debit = roundedPendingAmount
		debitTnx.TenantId = sheet.TenantId

		debitTnx.Memo = fmt.Sprintf("برگه انبار شماره %d ", sheet.ID)
		journal.Transactions = append(journal.Transactions, debitTnx)

		//credit
		creditTnx.DefaultAccountID = config.CreditAccountCode
		creditTnx.Credit = roundedPendingAmount
		creditTnx.TenantId = sheet.TenantId

		creditTnx.Memo = fmt.Sprintf("برگه انبار شماره %d ", sheet.ID)
		journal.Transactions = append(journal.Transactions, creditTnx)
	}
	return nil, journal
}
