package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"goledger/commons"
	"goledger/config"
	"goledger/external/tsp"
	commons2 "goledger/goledger-core/commons"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"math"
	"strings"
	"time"

	"github.com/360EntSecGroup-Skylar/excelize/v2"
	ptime "github.com/yaa110/go-persian-calendar"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type InvoiceService struct {
	DB *gorm.DB
}

type invoiceCreateOptions struct {
	ignoreJournal bool
	forceCash     bool
	quickSale     bool
	order         *OrderConversion
	proforma      *ProformaConversion
}

var ErrQuickSaleConfig = errors.New("quick sale requires a positive total, a sales journal and the configured cash receipt account")

func NewInvoiceService(db *gorm.DB) *InvoiceService {

	return &InvoiceService{DB: db}
}

// This function reads the Payment model from the input and stores it in the database.
func (service *InvoiceService) Create(entity *models.Invoice, configId uint64, tenantId int64, ignoreJournal bool, force_cash bool) (*models.Invoice, error) {
	return service.create(entity, configId, tenantId, invoiceCreateOptions{ignoreJournal: ignoreJournal, forceCash: force_cash})
}

func (service *InvoiceService) CreateFromOrder(entity *models.Invoice, configID uint64, tenantID int64, forceCash bool, conversion OrderConversion) (*models.Invoice, error) {
	return service.create(entity, configID, tenantID, invoiceCreateOptions{forceCash: forceCash, order: &conversion})
}

func (service *InvoiceService) CreateFromProforma(entity *models.Invoice, configID uint64, tenantID int64, forceCash bool, conversion ProformaConversion) (*models.Invoice, error) {
	return service.create(entity, configID, tenantID, invoiceCreateOptions{forceCash: forceCash, proforma: &conversion})
}

func (service *InvoiceService) CreateQuickSale(entity *models.Invoice, tenantID int64) (*models.Invoice, error) {
	if entity == nil || entity.InvoiceType != models.InvoiceTypeSale || entity.ID != 0 ||
		entity.JournalId != 0 || entity.InventorySheetId != 0 || entity.PaymentId != 0 || entity.Payment != nil {
		return nil, ErrQuickSaleConfig
	}
	return service.create(entity, 0, tenantID, invoiceCreateOptions{forceCash: true, quickSale: true})
}

func (service *InvoiceService) create(entity *models.Invoice, configId uint64, tenantId int64, options invoiceCreateOptions) (*models.Invoice, error) {
	var err error
	if entity == nil || entity.Lines == nil || len(entity.Lines) == 0 {
		err = errors.New(error_messages.EmptyInvoice)
		utils.Log("error", err.Error())
		return nil, err
	}

	tx := schemaHelper.Start(service.DB, tenantId)
	defer tx.Rollback()

	entity.SourceProformaID = nil
	if options.proforma != nil {
		if err := options.proforma.linkInvoice(tx, entity); err != nil {
			return nil, err
		}
	}

	var sourceOrder *models.Order
	conversion := options.order
	if conversion != nil {
		var err error
		sourceOrder, err = loadOrderForConversion(tx, conversion.OrderID, conversion.Version)
		if err != nil {
			return nil, err
		}
		if err := conversion.validateInvoice(sourceOrder, entity); err != nil {
			return nil, err
		}
	}

	configService := NewInvoiceConfigService(tx)
	inventoryService := NewInventoryService(tx)
	paymentService := NewPaymentService(tx)
	journalService := NewJournalService(tx)
	settingService := NewSettingService(tx)
	extraAccountService := NewExtraAccountService(tx)
	var config *models.InvoiceConfig
	var journal *models.Journal

	if configId > 0 {
		config, err = configService.FindById(configId, int(tenantId))
	} else {
		config, err = configService.FirstByInvoiceType(entity.InvoiceType, int(tenantId))

	}

	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	settings, err := settingService.FindByTenantId(uint(tenantId))
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	if settings == nil {
		err = errors.New(error_messages.SettingsIsNull)
		utils.Log("error", err.Error())
		return nil, err
	}

	if config == nil || config.ID == 0 {
		err := errors.New(error_messages.NullInvoiceConfig)
		utils.Log("error", err.Error())
		return nil, err
	}

	if options.quickSale && (!config.InsertJournal || config.PaymentType != models.RECEIVE || config.DefaultCashExtraAccountCode == 0) {
		return nil, ErrQuickSaleConfig
	}
	if options.quickSale {
		var cashAccounts int64
		err := tx.Model(&models.ExtraAccount{}).
			Joins("JOIN extra_account_types ON extra_account_types.id = extra_accounts.extra_account_type_id").
			Where("extra_accounts.code = ? AND extra_account_types.key = ? AND extra_account_types.deleted_at IS NULL", config.DefaultCashExtraAccountCode, "cash").
			Count(&cashAccounts).Error
		if err != nil {
			return nil, err
		}
		if cashAccounts != 1 {
			return nil, ErrQuickSaleConfig
		}
	}
	if options.forceCash {
		config.IsCash = true
	}

	person := extraAccountService.FindById(entity.PersonId, int(tenantId))
	if person == nil || person.ID <= 0 {
		entity.PersonExternalCode = strings.Trim(entity.PersonExternalCode, " ")
		entity.PersonExternalName = strings.Trim(entity.PersonExternalName, " ")
		if entity.PersonExternalCode != "" && entity.PersonExternalName != "" {
			person, err = extraAccountService.CreateByExternalCode("person",
				entity.PersonExternalCode,
				entity.PersonExternalName,
				entity.PersonExternalMeta,
				uint64(tenantId),
				tx)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			} else if person == nil {
				err = errors.New(error_messages.ExtraAccountNotFound)
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}
		} else {
			err = errors.New(error_messages.ExtraAccountNotFound)
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}
	ids, err := entity.CalculateAmountsWithRounding(tx, config.DecimalRoundType)
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := applyInvoiceCommission(tx, entity, nil); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := applyPurchaseLandedCost(entity); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := applySalesShipping(entity, settings, config.InsertJournal && !options.ignoreJournal); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if options.quickSale && entity.Amount <= 0 {
		return nil, ErrQuickSaleConfig
	}
	if err := validateInvoicePriceLevelRange(tx, entity); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := enforcePersonInvoicePolicy(tx, person, entity.InvoiceType, entity.BookId, entity.Amount, 0); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	entity.Meta = &commons2.JSONB{"config": config}

	var payment *models.Payment
	if config.PaymentType > 0 {
		err, payment = makePayment(entity, config, tx)
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}

	var sheet *models.InventorySheet
	if config.InventorySheetTypeId > 0 {
		err, sheet = makeInventorySheet(entity, config)
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}

	entity.Payment = nil
	entity.Visitor = nil

	err = tx.Model(&models.Invoice{}).Create(entity).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())
		return nil, err
	}

	if strings.Trim(entity.Description, " ") == "" {
		typeStr := ""
		switch entity.InvoiceType {
		case models.InvoiceTypeSale:
			typeStr = "فاکتور فروش"
			break
		case models.InvoiceTypeReturnSale:
			typeStr = "فاکتور برگشت از فروش"
			break
		case models.InvoiceTypePurchase:
			typeStr = "فاکتور خرید"
			break
		case models.InvoiceTypeReturnPurchase:
			typeStr = "فاکتور برگشت از خرید"
			break
		case models.InvoiceTypePerSale:
			typeStr = "پیش فاکتور فروش"
			break
		default:
			typeStr = "فاکتور"
		}
		entity.Description = fmt.Sprintf("%s به شماره سریال %d و شناسه %d", typeStr, entity.Serial, entity.ID)
	}

	if config.InsertJournal == true && !options.ignoreJournal {
		err, journal = makeInvoiceJournal(entity, config, settings, person)
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}

	if sheet != nil && sheet.Records != nil && len(sheet.Records) > 0 {
		sheet.InvoiceId = entity.ID
		sheet.Description = entity.Description
		ignoreJournal := false
		if entity.InvoiceType == models.InvoiceTypePurchase ||
			entity.InvoiceType == models.InvoiceTypeReturnPurchase {
			ignoreJournal = true
		}
		sheet, err = inventoryService.Create(sheet, tenantId, tx, ignoreJournal, false)
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}

	}

	if payment != nil && payment.Lines != nil && len(payment.Lines) > 0 {
		payment.InvoiceId = entity.ID
		payment.Description = entity.Description
		payment, err = paymentService.Create(payment, tenantId, tx)
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}

	if config.InsertJournal == true &&
		!options.ignoreJournal &&
		journal != nil &&
		journal.Transactions != nil &&
		len(journal.Transactions) > 0 {

		journal.RefId = entity.ID
		savedJournal, err := journalService.CreateByExternalCode(*journal, tx)
		if err != nil {
			utils.Log("error", err)
			schemaHelper.Rollback(tx)
			return nil, err
		}
		entity.JournalId = savedJournal.ID
	}
	paymentId := uint64(0)
	if payment != nil && payment.ID > 0 {
		paymentId = payment.ID
	}
	if options.quickSale && (paymentId == 0 || payment.JournalId == 0 || entity.JournalId == 0) {
		return nil, ErrQuickSaleConfig
	}

	sheetId := uint64(0)
	if sheet != nil {
		sheetId = sheet.ID
	}

	entity.Meta = &commons2.JSONB{"config": config}
	err = tx.Model(&models.Invoice{}).Where("id=?", entity.ID).
		Select("PaymentId", "InventorySheetId", "JournalId", "DateTime", "Description", "Meta").
		Updates(&models.Invoice{
			PaymentId:        paymentId,
			InventorySheetId: sheetId,
			JournalId:        entity.JournalId,
			DateTime:         entity.DateTime,
			Meta:             entity.Meta,
			Description:      entity.Description}).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	entity.PaymentId = paymentId
	entity.InventorySheetId = sheetId
	if conversion != nil {
		if err := saveOrderConversion(tx, sourceOrder, entity.ID, conversion.Quantities); err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	if entity.InvoiceType == models.InvoiceTypePurchase {
		go calculateCostAmount(ids, service.DB, tenantId)
	}

	//TODO send data to TSP
	go func(invoice *models.Invoice) {
		if person.Meta == nil {
			utils.Log("error", "person meta is nil")
			return
		}
		meta := *person.Meta
		eco, ok := meta["economic_code"]
		if !ok || eco == "" {
			utils.Log("error", "person meta does not have economic_code field")
			return
		}
		eco_number, ok := (eco).(string)
		if !ok {
			utils.Log("error", err.Error())
			return
		}
		//eco_number := "10100709826"
		payment := tsp.Payment{}
		payment.SetDefalut()

		header := tsp.Header{}
		header.SetDefalut()

		header.Indatim = fmt.Sprint(invoice.DateTime.UnixMilli())
		header.Indati2m = fmt.Sprint(invoice.DateTime.UnixMilli())
		header.Tins = "14008489993"
		header.Tinb = eco_number
		header.Tob = "2"
		header.Tprdis = fmt.Sprint(int(entity.BeforeDiscountAmount))
		header.Tdis = fmt.Sprint(int(entity.DiscountAmount))
		header.Tadis = fmt.Sprint(int(entity.Amount))
		header.Tvam = fmt.Sprint(int(entity.TaxAmount))
		header.Todam = "0"
		header.Tbill = fmt.Sprint(int(entity.Amount))
		header.Setm = "1"
		header.Tvop = fmt.Sprint(int(entity.TaxAmount))

		extension := make([]tsp.Extension, 0)
		req := &tsp.TspRequest{
			Date:      invoice.DateTime,
			Serial:    1000 * invoice.Serial,
			Payments:  []tsp.Payment{payment},
			Header:    &header,
			Extension: extension,
		}

		for _, line := range invoice.Lines {
			//	unitPrice := line.UnitPrice +

			if line.ProductId > 0 {

				body := tsp.Body{}
				body.SetDefalut()

				body.Sstid = "1234567891"
				body.Sstt = line.Product.Title
				body.Am = fmt.Sprint(int(line.Quantity))
				body.Mu = "عدد"
				body.Fee = fmt.Sprint(int(line.UnitPrice))
				body.Prdis = fmt.Sprint(int(line.BeforeDiscountAmount))
				body.Dis = fmt.Sprint(int(line.DiscountAmount))
				body.Adis = fmt.Sprint(int(line.AfterDiscountAmount))
				body.Vam = fmt.Sprint(int(line.TaxAmount))
				body.Vop = fmt.Sprint(int(line.TaxAmount))
				body.Vra = "0.09"
				body.Tsstam = fmt.Sprint(int(line.Amount))

				req.Body = append(req.Body, body)
			}
		}

		resp, err := tsp.Send(req)
		if err != nil {
			utils.Log("error", err)
		}
		if resp != nil {
			utils.Log("info", fmt.Sprintf("tsp response: %+v", resp))
		}

	}(entity)
	return entity, nil
}

// This function finds Payment by given id and returns funded Book
func (service *InvoiceService) FindById(id uint64, tenantId int64) (*models.Invoice, error) {
	tx := schemaHelper.Start(service.DB, tenantId)
	model := &models.Invoice{}
	err := tx.Preload("Lines").
		Preload("Lines.Product").
		Preload("Lines.Unit").
		Preload("Lines.BigUnit").
		Preload("Lines.Product.Taxes").
		//	Preload("Lines.Meta").
		Preload("Warehouse").
		Preload("Person").
		Preload("Visitor").
		Preload("Payment").
		Preload("Payment.Person").
		Preload("Payment.Lines").
		Preload("Payment.Lines.ExtraAccount").
		Preload("Payment.Lines.Cheque").
		Preload("InventorySheet").
		Preload("InventorySheet.Person").
		Preload("InventorySheet.Records").
		Where("id=? ", id).Find(model).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return model, nil
}

/*
*
remove Payment from database by given book id
If the Payment is deleted, code 1 will be returned. Otherwise, code 0 will be returned
*/
func (service *InvoiceService) DeleteById(id uint, tenantId int64) (int64, error) {
	inventoryService := NewInventoryService(service.DB)
	paymentService := NewPaymentService(service.DB)

	tx := schemaHelper.Start(service.DB, tenantId)

	var invoice models.Invoice
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", id).Preload("Lines").Find(&invoice).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())
		return -2, err
	}

	if invoice.ID <= 0 {
		schemaHelper.Rollback(tx)
		msg := fmt.Sprintf("%s|%d", error_messages.InvoiceNotFound, id)
		err = errors.New(msg)
		return -3, err
	}
	if err = ensureJournalMutable(tx, invoice.JournalId); err != nil {
		schemaHelper.Rollback(tx)
		return -2, err
	}
	if invoice.InvoiceType == models.InvoiceTypePerSale {
		if err := ensureProformaUnconverted(tx, invoice.ID); err != nil {
			schemaHelper.Rollback(tx)
			return -6, err
		}
	}

	// an invoice that other documents depend on cannot simply disappear
	var allocations, orderLinks int64
	if err = tx.Model(&models.PaymentAllocation{}).Where("invoice_id = ?", id).Count(&allocations).Error; err != nil {
		schemaHelper.Rollback(tx)
		return -2, err
	}
	if allocations > 0 {
		schemaHelper.Rollback(tx)
		return -5, ErrInvoiceHasAllocations
	}
	if err = tx.Model(&models.OrderInvoice{}).Where("invoice_id = ?", id).Count(&orderLinks).Error; err != nil {
		schemaHelper.Rollback(tx)
		return -2, err
	}
	if orderLinks > 0 {
		schemaHelper.Rollback(tx)
		return -6, ErrInvoiceLinkedToOrder
	}

	if invoice.PaymentId > 0 {
		resCode, err := paymentService.DeleteById(invoice.PaymentId, tenantId, tx)
		if err != nil && resCode != -3 {
			schemaHelper.Rollback(tx)
			utils.Log("error", err.Error())
			return -4, err
		}
	}

	if invoice.InventorySheetId > 0 {
		err = inventoryService.DeleteById(invoice.InventorySheetId, tenantId, tx)
		if err != nil {
			schemaHelper.Rollback(tx)
			utils.Log("error", err.Error())
			return -5, err
		}
	}

	if invoice.JournalId > 0 {
		err = tx.Where("id =?", invoice.JournalId).Delete(&models.Journal{}).Error
		if err != nil {
			schemaHelper.Rollback(tx)
			utils.Log("error", err.Error())
			return -5, err
		}
		err = tx.Where("journal_id =?", invoice.JournalId).Delete(&models.Transaction{}).Error
		if err != nil {
			schemaHelper.Rollback(tx)
			utils.Log("error", err.Error())
			return -5, err
		}
	}

	err = tx.Where("invoice_id=?", id).Delete(models.InvoiceLine{}).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())
		return -6, err
	}

	res := tx.Where("id=?", id).Delete(models.Invoice{})
	if res.Error != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", res.Error.Error())
		return -7, res.Error
	}

	schemaHelper.Commit(tx)
	if invoice.InvoiceType == models.InvoiceTypePurchase {
		var ids []uint64
		for _, line := range invoice.Lines {
			ids = append(ids, line.ProductId)
		}
		go calculateCostAmount(ids, service.DB, tenantId)
	}
	return res.RowsAffected, nil
}

// This function returns array of Payment
func (service *InvoiceService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering, ignorePagination bool) commons.ResultSet {

	params := &helpers.FindAllParams{
		TenantId:         tenantId,
		Model:            models.Invoice{},
		Db:               service.DB,
		Page:             page,
		PerPage:          perPage,
		OrderBy:          orderBy,
		Filters:          filters,
		PreLoads:         &[]string{"Person", "Warehouse"},
		Selects:          &[]string{"id", "serial", "date_time", "description", "person_id", "amount", "tax_amount", "discount_amount", "contact_name", "contact_phone", "created_at", "invoice_type", "journal_id", "payment_id", "payed_amount"},
		IgnorePagination: ignorePagination,
	}
	resultSet := helpers.FindAllGeneric(params)

	return resultSet
}

// This function updates the given Book
func (service *InvoiceService) Update(model *models.Invoice, configId uint64, tenantId int64, ignoreJournal bool, force_cash bool) (*models.Invoice, error) {

	//journalService := NewJournalService(service.DB)
	//settingService := NewSettingService(service.DB)
	//extraAccountService := NewExtraAccountService(service.DB)
	//
	//setting, err := settingService.FindByTenantId(uint(tenantId))
	//if err != nil {
	//	utils.Log("error", err.Error())
	//	return nil, err
	//}

	tx := schemaHelper.Start(service.DB, tenantId)

	configService := NewInvoiceConfigService(tx)
	inventoryService := NewInventoryService(tx)
	paymentService := NewPaymentService(tx)
	journalService := NewJournalService(tx)
	settingService := NewSettingService(tx)
	extraAccountService := NewExtraAccountService(tx)
	var ids []uint64
	var config *models.InvoiceConfig
	var err error
	var journal *models.Journal
	if configId > 0 {
		config, err = configService.FindById(configId, int(tenantId))
	} else {
		config, err = configService.FirstByInvoiceType(model.InvoiceType, int(tenantId))

	}
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	if config == nil || config.ID == 0 {
		err := errors.New(error_messages.NullInvoiceConfig)
		utils.Log("error", err.Error())
		return nil, err
	}

	if force_cash == true {
		config.IsCash = true
	}
	settings, err := settingService.FindByTenantId(uint(tenantId))
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	if settings == nil {
		err = errors.New(error_messages.SettingsIsNull)
		utils.Log("error", err.Error())
		return nil, err
	}

	var invoice models.Invoice
	err = tx.Model(&models.Invoice{}).
		Preload("Lines").
		Preload("Person").
		Where("id=?", model.ID).Find(&invoice).Error
	if err != nil {

		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}

	// optimistic lock: reject the update when someone saved the invoice after this client loaded it
	// (clients that do not send a version yet are tolerated)
	if invoice.ID != 0 {
		currentVersion := invoice.Version
		if currentVersion <= 0 {
			currentVersion = 1
		}
		if err := CheckVersion(currentVersion, model.Version, true); err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if err := ensureJournalMutable(tx, invoice.JournalId); err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}

	person := extraAccountService.FindById(model.PersonId, int(tenantId))
	if person == nil || person.ID <= 0 {

		model.PersonExternalCode = strings.Trim(model.PersonExternalCode, " ")
		model.PersonExternalName = strings.Trim(model.PersonExternalName, " ")
		if model.PersonExternalCode != "" && model.PersonExternalName != "" {
			person, err = extraAccountService.CreateByExternalCode("person",
				model.PersonExternalCode,
				model.PersonExternalName,
				model.PersonExternalMeta,
				uint64(tenantId),
				tx)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			} else if person == nil {
				err = errors.New(error_messages.ExtraAccountNotFound)
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}
		} else {
			err = errors.New(error_messages.ExtraAccountNotFound)
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}

	if strings.Trim(model.Description, " ") == "" {
		model.Description = fmt.Sprintf("فاکتور به شماره %d", invoice.ID)
	}

	if model.Meta == nil {
		model.Meta = invoice.Meta
	}
	if model.Meta == nil || *model.Meta == nil {
		model.Meta = &commons2.JSONB{}
	}
	(*model.Meta)["config"] = config

	err = tx.Model(&models.Invoice{}).
		Where("id=?", invoice.ID).Select("PersonId", "DateTime", "Meta", "Description", "RefNumber", "BookId", "ContactName", "ContactPhone", "VisitorId", "WarehouseId", "PriceLevelId", "ShippingAmount", "ExtraCostAmount", "CounterpartyName", "DueDate").Updates(models.Invoice{
		DueDate:          model.DueDate,
		PriceLevelId:     model.PriceLevelId,
		ShippingAmount:   model.ShippingAmount,
		ExtraCostAmount:  model.ExtraCostAmount,
		CounterpartyName: model.CounterpartyName,
		PersonId:         model.PersonId,
		DateTime:         model.DateTime,
		Meta:             model.Meta,
		Description:      model.Description,
		RefNumber:        model.RefNumber,
		BookId:           model.BookId,
		ContactName:      model.ContactName,
		ContactPhone:     model.ContactPhone,
		VisitorId:        model.VisitorId,
		WarehouseId:      model.WarehouseId,
	}).Error

	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return nil, err
	}

	var deleteList []*models.InvoiceLine
	var updateMap map[*models.InvoiceLine]*models.InvoiceLine
	updateMap = make(map[*models.InvoiceLine]*models.InvoiceLine)
	//var updateList []*models.PaymentLine
	var insertList []*models.InvoiceLine

	model.DiscountAmount = 0
	model.TaxAmount = 0
	model.Amount = 0
	model.TotalServiceAmount = 0
	model.TotalGoodsAmount = 0

	for _, modelLine := range model.Lines {

		err = modelLine.CalculateInvoiceLineWithRounding(tx, config.DecimalRoundType)
		if err != nil {
			utils.Log("error", err)
			schemaHelper.Rollback(tx)
			return nil, err
		}

		ids = append(ids, modelLine.ProductId)
		if modelLine.ID == 0 {

			insertList = append(insertList, modelLine)
		}

		model.DiscountAmount += modelLine.DiscountAmount
		model.TaxAmount += modelLine.TaxAmount
		model.Amount += modelLine.Amount

		if modelLine.Product.IsService == true {
			model.TotalServiceAmount += modelLine.AmountNet
		} else {
			model.TotalGoodsAmount += modelLine.AmountNet
		}

		modelLine.BookId = model.BookId
		modelLine.InvoiceId = invoice.ID

	}
	if err := applyInvoiceCommission(tx, model, &invoice); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := applyPurchaseLandedCost(model); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := applySalesShipping(model, settings, config.InsertJournal && !ignoreJournal); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := validateInvoicePriceLevelRange(tx, model); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	policyBookID := model.BookId
	if policyBookID == 0 {
		policyBookID = invoice.BookId
	}
	if err := enforcePersonInvoicePolicy(tx, person, model.InvoiceType, policyBookID, model.Amount, invoice.JournalId); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	for _, line := range invoice.Lines {
		var exists *models.InvoiceLine

		for _, modelLine := range model.Lines {
			modelLine.InvoiceId = model.ID
			if modelLine.ID > 0 && modelLine.ID == line.ID {
				exists = modelLine
				break
			}
		}

		if exists != nil {
			exists.ID = line.ID
			updateMap[line] = exists

		} else {
			ids = append(ids, line.ProductId)
			deleteList = append(deleteList, line)

		}
	}

	var payment *models.Payment
	if config.PaymentType > 0 {

		err, payment = makePayment(model, config, tx)
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}

	}

	var sheet *models.InventorySheet
	if config.InventorySheetTypeId > 0 {

		err, sheet = makeInventorySheet(model, config)
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}

	if config.InsertJournal == true && ignoreJournal == false {

		err, journal = makeInvoiceJournal(model, config, settings, person)
		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			return nil, err
		}

		journal.ID = model.JournalId
	}

	for _, dl := range deleteList {

		err = tx.Where("invoice_id=? and id=?", invoice.ID, dl.ID).Delete(models.InvoiceLine{}).Error
		if err != nil {
			utils.Log("error", err)
			schemaHelper.Rollback(tx)
			return nil, err
		}

	}

	for _, upd := range updateMap {

		upd.InvoiceId = invoice.ID
		upd.BookId = model.BookId

		res2B, _ := json.Marshal(upd)
		fmt.Println(string(res2B))
		err = tx.Model(&models.InvoiceLine{}).Where("invoice_id=? and id =?", invoice.ID, upd.ID).Select("*").Updates(upd).Error
		if err != nil {
			utils.Log("error", err)
			schemaHelper.Rollback(tx)
			return nil, err
		}

	}

	for _, ins := range insertList {
		ins.InvoiceId = invoice.ID
		ins.BookId = model.BookId
		p := ins.Product
		ins.Product = nil
		err = tx.Model(models.InvoiceLine{}).Create(ins).Error
		if err != nil {
			utils.Log("error", err)
			schemaHelper.Rollback(tx)
			return nil, err
		}
		ins.Product = p

	}

	if invoice.InventorySheetId > 0 {

		invoice.InventorySheet = nil
		if sheet != nil && sheet.Records != nil && len(sheet.Records) > 0 {
			sheet.InvoiceId = invoice.ID
			sheet.ID = invoice.InventorySheetId
			ignoreJournal := false
			if invoice.InvoiceType == models.InvoiceTypePurchase ||
				invoice.InvoiceType == models.InvoiceTypeReturnPurchase {
				ignoreJournal = true
			}
			sheet, err = inventoryService.Update(sheet, tenantId, tx, ignoreJournal)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}

		} else {
			err = inventoryService.DeleteById(invoice.InventorySheetId, tenantId, tx)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}
			invoice.InventorySheetId = 0

		}
	} else {
		ignoreJournal := false
		if invoice.InvoiceType == models.InvoiceTypePurchase ||
			invoice.InvoiceType == models.InvoiceTypeReturnPurchase {
			ignoreJournal = true
		}
		if sheet != nil && sheet.Records != nil && len(sheet.Records) > 0 {
			sheet, err = inventoryService.Create(sheet, tenantId, tx, ignoreJournal, false)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}
			invoice.InventorySheetId = sheet.ID
		}

	}

	if invoice.PaymentId > 0 {

		invoice.Payment = nil
		if payment != nil && payment.Lines != nil && len(payment.Lines) > 0 {
			payment.InvoiceId = model.ID
			payment.ID = invoice.PaymentId
			payment, err = paymentService.Update(payment, tenantId, tx)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}

		} else {
			_, err = paymentService.DeleteById(invoice.PaymentId, tenantId, tx)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}
			invoice.PaymentId = 0

		}
	} else {

		if config.PaymentType > 0 && payment != nil && payment.Lines != nil && len(payment.Lines) > 0 {
			payment, err = paymentService.Create(payment, tenantId, tx)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}
			invoice.PaymentId = payment.ID

		}
	}

	if config.InsertJournal == true &&
		ignoreJournal == false &&
		journal != nil &&
		journal.Transactions != nil &&
		len(journal.Transactions) > 0 {

		journal.RefId = model.ID
		var savedJournal *models.Journal
		if invoice.JournalId > 0 {
			journal.ID = invoice.JournalId
			savedJournal, err = journalService.UpdateByCode(journal, tx)

		} else {
			savedJournal, err = journalService.CreateByExternalCode(*journal, tx)

		}
		if err != nil {
			utils.Log("error", err)
			schemaHelper.Rollback(tx)
			return nil, err
		}

		if savedJournal == nil {
			err = errors.New(error_messages.JournalEmptyError)
			utils.Log("error", err)
			schemaHelper.Rollback(tx)
			return nil, err
		}

		model.JournalId = savedJournal.ID

	} else {
		if invoice.JournalId > 0 {
			if err := ensureJournalMutable(tx, invoice.JournalId); err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}

			err = tx.Where("id =?", invoice.JournalId).Delete(&models.Journal{}).Error
			if err != nil {
				schemaHelper.Rollback(tx)
				utils.Log("error", err.Error())
				return nil, err
			}

			err = tx.Where("journal_id =?", invoice.JournalId).Delete(&models.Transaction{}).Error
			if err != nil {
				schemaHelper.Rollback(tx)
				utils.Log("error", err.Error())
				return nil, err
			}

			model.JournalId = 0
		}
	}
	paymentId := uint64(0)
	if payment != nil && payment.Lines != nil && len(payment.Lines) > 0 && payment.ID > 0 {
		paymentId = payment.ID
	}

	// amounts settled through payment allocations must survive an invoice edit
	// (the recalculation above restarts PayedAmount from the invoice's own payment)
	var allocatedAmount float64
	if err = tx.Model(&models.PaymentAllocation{}).Where("invoice_id = ?", invoice.ID).
		Select("COALESCE(SUM(amount),0)").Scan(&allocatedAmount).Error; err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}
	model.PayedAmount = AddPayed(model.PayedAmount, allocatedAmount)
	model.IsCleared = InvoiceIsCleared(model.Amount, model.PayedAmount)

	err = tx.Model(&models.Invoice{}).Where("id=?", invoice.ID).
		Select("Amount", "TaxAmount", "InventorySheetId", "JournalId", "PaymentId", "PayedAmount", "IsCleared", "DiscountAmount", "TotalServiceAmount", "TotalGoodsAmount", "ExtraCostAmount", "ShippingAmount", "CommissionPercent", "CommissionAmount", "Version").
		Updates(&models.Invoice{
			IsCleared:          model.IsCleared,
			TotalServiceAmount: model.TotalServiceAmount,
			TotalGoodsAmount:   model.TotalGoodsAmount,
			ExtraCostAmount:    model.ExtraCostAmount,
			ShippingAmount:     model.ShippingAmount,
			CommissionPercent:  model.CommissionPercent,
			CommissionAmount:   model.CommissionAmount,
			Version:            nextInvoiceVersion(invoice.Version),
			Amount:             model.Amount,
			TaxAmount:          model.TaxAmount,
			InventorySheetId:   invoice.InventorySheetId,
			JournalId:          model.JournalId,
			PaymentId:          paymentId,
			PayedAmount:        model.PayedAmount,
			DiscountAmount:     model.DiscountAmount}).Error

	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}

	schemaHelper.Commit(tx)
	model.Version = nextInvoiceVersion(invoice.Version)
	if invoice.InvoiceType == models.InvoiceTypePurchase {
		go calculateCostAmount(ids, service.DB, tenantId)
	}
	return model, nil
}

// nextInvoiceVersion returns the optimistic-lock version after one more save.
func nextInvoiceVersion(current int) int {
	if current <= 0 {
		current = 1
	}
	return current + 1
}

func calculateCostAmount(ids []uint64, db *gorm.DB, tenantId int64) {

	//if ids != nil && len(ids) > 0 {
	//	tx := schemaHelper.Start(db, tenantId)
	//	err := tx.Exec(`
	//   UPDATE "products" p
	//   SET cost_mean_amount=subquery.cost_mean
	//   FROM
	//  (select l.product_id as product_id,  Round(COALESCE(SUM(l.amount_net) / SUM(l.quantity),0)) as cost_mean
	//   from "invoice_lines" l
	//   join "invoices" i on  i.id = l.invoice_id
	//   where i.invoice_type= 4  and l.deleted_at is null group by l.product_id) AS subquery
	//   WHERE p.id=subquery.product_id and p.id in (?);
	//   `, ids).Error
	//	if err != nil {
	//		utils.Log("warning", err.Error())
	//		schemaHelper.Rollback(tx)
	//	} else {
	//		schemaHelper.Commit(tx)
	//	}
	//}

}

func applySalesShipping(invoice *models.Invoice, setting *models.Setting, insertJournal bool) error {
	if invoice.InvoiceType != models.InvoiceTypeSale && invoice.InvoiceType != models.InvoiceTypePerSale {
		return nil
	}
	if invoice.ShippingAmount < 0 || math.IsNaN(invoice.ShippingAmount) || math.IsInf(invoice.ShippingAmount, 0) {
		return errors.New("shipping amount must be a non-negative number")
	}
	invoice.ShippingAmount = utils.RoundAmount(invoice.ShippingAmount)
	if invoice.InvoiceType == models.InvoiceTypeSale && insertJournal && invoice.ShippingAmount > 0 && setting.ShippingAccountCode <= 0 {
		return errors.New("configure the shipping account in business settings before posting shipping charges")
	}
	invoice.Amount += invoice.ShippingAmount
	return nil
}

func applyPurchaseLandedCost(invoice *models.Invoice) error {
	for _, line := range invoice.Lines {
		line.LandedCostShare = 0
	}
	if invoice.InvoiceType != models.InvoiceTypePurchase || invoice.ExtraCostAmount == 0 {
		return nil
	}

	var goods []*models.InvoiceLine
	var weights []float64
	for _, line := range invoice.Lines {
		if !line.Product.IsService {
			goods = append(goods, line)
			weights = append(weights, line.AfterDiscountAmount)
		}
	}
	shares, err := AllocateLandedCost(weights, invoice.ExtraCostAmount)
	if err != nil {
		return err
	}
	invoice.ExtraCostAmount = utils.RoundAmount(invoice.ExtraCostAmount)
	invoice.Amount += invoice.ExtraCostAmount
	for index, line := range goods {
		line.LandedCostShare = shares[index]
	}
	return nil
}

func makeInventorySheet(invoice *models.Invoice, config *models.InvoiceConfig) (error, *models.InventorySheet) {

	if invoice == nil || invoice.Lines == nil || len(invoice.Lines) == 0 {
		err := errors.New(error_messages.EmptyInvoice)
		return err, nil
	}

	if config == nil || config.InventorySheetType == nil {
		err := errors.New(error_messages.NullInvoiceConfig)
		return err, nil
	}

	if invoice.InvoiceType != config.InvoiceType {
		err := errors.New(error_messages.IncompatibleInvoiceType)
		return err, nil
	}

	if config.InventorySheetTypeId <= 0 {
		return nil, nil
	}
	sheet := &models.InventorySheet{

		BookId:          invoice.BookId,
		InvoiceId:       invoice.ID,
		WarehouseId:     invoice.WarehouseId,
		DateTime:        invoice.DateTime,
		Description:     invoice.Description,
		SheetTypeId:     config.InventorySheetTypeId,
		InventoryEffect: config.InventorySheetType.Effect,
		IsAutomatic:     true,
		PersonId:        invoice.PersonId,
		RefMemo:         invoice.RefNumber,
	}

	sheet.ID = invoice.InventorySheetId

	for _, line := range invoice.Lines {
		if line.Product == nil {
			err := errors.New(error_messages.ProductNotfound)
			return err, nil
		}

		if line.Product.IsService == true {
			continue
		} else {
			record := &models.InventoryRecord{
				InventoryEffect:  sheet.InventoryEffect,
				Description:      line.Description,
				WarehouseId:      sheet.WarehouseId,
				DateTime:         sheet.DateTime,
				BookId:           sheet.BookId,
				ProductId:        line.ProductId,
				UnitId:           line.UnitId,
				BigUnitId:        line.BigUnitId,
				UnitRatio:        line.UnitRatio,
				InventorySheetId: sheet.ID,
				Quantity:         line.Quantity,
				QuantityBigUnit:  line.QuantityBigUnit,
				QuantityUnit:     line.QuantityUnit,
			}

			record.Amount = line.AmountNet
			if invoice.InvoiceType == models.InvoiceTypePurchase {
				record.Amount += line.LandedCostShare
			}
			if line.Quantity > 0 {
				record.UnitAmount = record.Amount / line.Quantity
			}

			//if sheet.InventoryEffect == models.InventoryEffectIncrease {
			//	sheet.CostAmount +=  record.Amount
			//}

			sheet.Records = append(sheet.Records, record)
		}
	}

	return nil, sheet
}

func makePayment(invoice *models.Invoice, config *models.InvoiceConfig, tx *gorm.DB) (error, *models.Payment) {

	if invoice == nil || invoice.Lines == nil || len(invoice.Lines) == 0 {
		err := errors.New(error_messages.EmptyInvoice)
		return err, nil
	}

	if config == nil {
		err := errors.New(error_messages.NullInvoiceConfig)
		return err, nil
	}

	if invoice.InvoiceType != config.InvoiceType {
		err := errors.New(error_messages.IncompatibleInvoiceType)
		return err, nil
	}

	if config.PaymentType == models.NO_PAYMENT {
		return nil, nil
	}

	if config.IsCash == false {
		if invoice.Payment != nil {
			invoice.Payment.BookID = invoice.BookId
			invoice.Payment.TenantId = invoice.TenantId
			invoice.Payment.PersonId = invoice.PersonId
			invoice.Payment.DateTime = invoice.DateTime
			invoice.Payment.Description = invoice.Description
			invoice.Payment.Amount = 0
			if invoice.Payment.Lines != nil && len(invoice.Payment.Lines) > 0 {
				for _, line := range invoice.Payment.Lines {
					invoice.Payment.Amount += line.Amount
					line.BookID = invoice.BookId
					line.DateTime = invoice.DateTime
				}
				invoice.PayedAmount = invoice.Payment.Amount
			} else {
				return nil, nil
			}

		}

		return nil, invoice.Payment
	}

	if config.DefaultCashExtraAccountCode == 0 {
		err := errors.New(error_messages.EmptyCashAccountForInvoiceConfig)
		return err, nil
	}

	var extraAccount models.ExtraAccount
	err := tx.Model(&models.ExtraAccount{}).Where("code=?", config.DefaultCashExtraAccountCode).Find(&extraAccount).Error
	if err != nil {
		return err, nil
	}

	if extraAccount.ID <= 0 {
		err := errors.New(error_messages.ExtraAccountNotFound)
		return err, nil
	}
	payment := &models.Payment{
		Amount:      invoice.Amount,
		DateTime:    invoice.DateTime,
		Description: invoice.Description,
		//RefNumber: invoice.RefNumber,
		PersonId:    invoice.PersonId,
		InvoiceId:   invoice.ID,
		BookID:      invoice.BookId,
		PaymentType: config.PaymentType,
	}
	payment.ID = invoice.PaymentId
	payment.TenantId = invoice.TenantId
	paymentLine := &models.PaymentLine{
		BookID:         payment.BookID,
		Description:    payment.Description,
		DateTime:       payment.DateTime,
		Amount:         payment.Amount,
		ExtraAccountId: extraAccount.ID,
		LineType:       models.LineTypeCash,
	}
	paymentLine.TenantId = invoice.TenantId
	payment.Lines = append(payment.Lines, paymentLine)
	invoice.PayedAmount = payment.Amount
	return nil, payment
}

func makeInvoiceJournal(invoice *models.Invoice, config *models.InvoiceConfig, setting *models.Setting, person *models.ExtraAccount) (error, *models.Journal) {

	if invoice == nil || invoice.Lines == nil || len(invoice.Lines) == 0 {
		err := errors.New(error_messages.EmptyInvoice)
		return err, nil
	}

	if config == nil || config.InventorySheetType == nil {
		err := errors.New(error_messages.NullInvoiceConfig)
		return err, nil
	}

	if invoice.InvoiceType != config.InvoiceType {
		err := errors.New(error_messages.IncompatibleInvoiceType)
		return err, nil
	}
	if invoice.InvoiceType != models.InvoiceTypePerSale {
		if setting == nil {
			return errors.New(error_messages.SettingsIsNull), nil
		}
		if person == nil {
			return errors.New(error_messages.ExtraAccountNotFound), nil
		}
	}
	for _, line := range invoice.Lines {
		if line == nil || line.Product == nil {
			return errors.New(error_messages.ProductNotfound), nil
		}
		if line.AmountNet > 0 && line.Product.ExtraAccountID > 0 && line.Product.ExtraAccount == nil {
			return errors.New(error_messages.ExtraAccountNotFound), nil
		}
	}

	//extraAccountService := NewExtraAccountService(db)

	journal := &models.Journal{
		IsAutomatic: true,
		BookID:      invoice.BookId,
		Approved:    true,
		Datetime:    invoice.DateTime,
		Memo:        invoice.Description,
		RefId:       invoice.ID,
	}

	journal.ID = invoice.JournalId
	journal.Status = enums.JournalStatuses().PENDING
	journal.Type = enums.JournalTypes().NormalJournal
	journal.TenantId = invoice.TenantId
	personTnx := &models.Transaction{}
	taxTnx := &models.Transaction{}
	discountTnx := &models.Transaction{}
	goodsTnx := &models.Transaction{}
	servicesTnx := &models.Transaction{}

	switch invoice.InvoiceType {
	case models.InvoiceTypeSale:

		//person
		personTnx.DefaultAccountID = uint64(setting.ReceivableAccountCode)
		personTnx.Debit = invoice.Amount
		personTnx.TenantId = invoice.TenantId
		personTnx.BookID = invoice.BookId
		personTnx.ExtraAccountID = uint64(person.Code)
		personTnx.Memo = fmt.Sprintf("فاکتور فروش شماره %d", invoice.ID)
		journal.Transactions = append(journal.Transactions, personTnx)
		if invoice.ShippingAmount > 0 {
			journal.Transactions = append(journal.Transactions, &models.Transaction{
				DefaultAccountID: uint64(setting.ShippingAccountCode),
				Credit:           invoice.ShippingAmount,
				Memo:             "کرایه حمل فاکتور فروش",
			})
		}

		//discount
		if invoice.DiscountAmount > 0 {
			discountTnx.DefaultAccountID = config.DiscountAccountCode
			discountTnx.Debit = invoice.DiscountAmount
			discountTnx.TenantId = invoice.TenantId
			discountTnx.BookID = invoice.BookId
			//personTnx.ExtraAccountID = invoice.PersonId
			discountTnx.Memo = fmt.Sprintf("فاکتور فروش شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, discountTnx)
		}

		pendingServiceAmount := float64(0)
		pendingGoodsAmount := float64(0)
		for _, line := range invoice.Lines {
			if line.AmountNet > 0 {
				if line.Product != nil && line.Product.ExtraAccountID > 0 {
					creditAccount := config.GoodsAccountCode
					if line.Product.IsService {
						creditAccount = config.ServicesAccountCode
					}
					lineTnx := &models.Transaction{}
					lineTnx.DefaultAccountID = creditAccount
					lineTnx.Credit = line.AmountNet
					lineTnx.TenantId = invoice.TenantId
					lineTnx.BookID = invoice.BookId
					lineTnx.ExtraAccountID = uint64(line.Product.ExtraAccount.Code)
					lineTnx.Memo = fmt.Sprintf("فاکتور فروش شماره %d کالا/خدمات: %s %s", invoice.ID, line.Product.Code, line.Product.Title)
					journal.Transactions = append(journal.Transactions, lineTnx)
				} else {
					if line.Product.IsService {
						pendingServiceAmount += line.AmountNet
					} else {
						pendingGoodsAmount += line.AmountNet
					}
				}
			}
		}

		//goods
		if pendingGoodsAmount > 0 {

			goodsTnx.DefaultAccountID = config.GoodsAccountCode
			goodsTnx.Credit = pendingGoodsAmount
			goodsTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			goodsTnx.Memo = fmt.Sprintf("فاکتور فروش شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, goodsTnx)
		}

		//services
		if pendingServiceAmount > 0 {

			servicesTnx.DefaultAccountID = config.ServicesAccountCode
			servicesTnx.Credit = pendingServiceAmount
			servicesTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			servicesTnx.Memo = fmt.Sprintf("فاکتور فروش شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, servicesTnx)
		}

		//tax
		if invoice.TaxAmount > 0 {
			taxTnx.DefaultAccountID = config.TaxAccountCode
			taxTnx.Credit = invoice.TaxAmount
			taxTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			taxTnx.Memo = fmt.Sprintf("فاکتور فروش شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, taxTnx)
		}

		break
	case models.InvoiceTypeReturnSale:

		pendingServiceAmount := float64(0)
		pendingGoodsAmount := float64(0)
		for _, line := range invoice.Lines {
			if line.AmountNet > 0 {
				if line.Product != nil && line.Product.ExtraAccountID > 0 {
					debitAccount := config.GoodsAccountCode
					if line.Product.IsService {
						debitAccount = config.ServicesAccountCode
					}
					lineTnx := &models.Transaction{}
					lineTnx.DefaultAccountID = debitAccount
					lineTnx.Debit = line.AmountNet
					lineTnx.TenantId = invoice.TenantId
					lineTnx.BookID = invoice.BookId
					lineTnx.ExtraAccountID = uint64(line.Product.ExtraAccount.Code)
					lineTnx.Memo = fmt.Sprintf("فاکتور برگشت از فروش  شماره %d کالا/خدمات: %s %s", invoice.ID, line.Product.Code, line.Product.Title)
					journal.Transactions = append(journal.Transactions, lineTnx)
				} else {
					if line.Product.IsService {
						pendingServiceAmount += line.AmountNet
					} else {
						pendingGoodsAmount += line.AmountNet
					}
				}
			}
		}

		//goods
		if pendingGoodsAmount > 0 {

			goodsTnx.DefaultAccountID = config.GoodsAccountCode
			goodsTnx.Debit = pendingGoodsAmount
			goodsTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			goodsTnx.Memo = fmt.Sprintf("فاکتور برگشت از فروش شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, goodsTnx)
		}

		//services
		if pendingServiceAmount > 0 {

			servicesTnx.DefaultAccountID = config.ServicesAccountCode
			servicesTnx.Debit = pendingServiceAmount
			servicesTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			servicesTnx.Memo = fmt.Sprintf("فاکتور برگشت از فروش شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, servicesTnx)
		}

		//tax
		if invoice.TaxAmount > 0 {
			taxTnx.DefaultAccountID = config.TaxAccountCode
			taxTnx.Debit = invoice.TaxAmount
			taxTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			taxTnx.Memo = fmt.Sprintf("فاکتور برگشت از فروش شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, taxTnx)
		}

		//person
		personTnx.DefaultAccountID = uint64(setting.ReceivableAccountCode)
		personTnx.Credit = invoice.Amount
		personTnx.TenantId = invoice.TenantId

		personTnx.ExtraAccountID = uint64(person.Code)
		personTnx.Memo = fmt.Sprintf("فاکتور برگشت از فروش شماره %d", invoice.ID)
		journal.Transactions = append(journal.Transactions, personTnx)

		//discount
		if invoice.DiscountAmount > 0 {
			discountTnx.DefaultAccountID = config.DiscountAccountCode
			discountTnx.Credit = invoice.DiscountAmount
			discountTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			discountTnx.Memo = fmt.Sprintf("فاکتور برگشت از فروش شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, discountTnx)
		}

		break
	case models.InvoiceTypePurchase:

		pendingServiceAmount := float64(0)
		pendingGoodsAmount := float64(0)
		for _, line := range invoice.Lines {
			if line.AmountNet > 0 {
				if line.Product != nil && line.Product.ExtraAccountID > 0 {
					debitAccount := config.GoodsAccountCode
					if line.Product.IsService {
						debitAccount = config.ServicesAccountCode
					}
					lineTnx := &models.Transaction{}
					lineTnx.DefaultAccountID = debitAccount
					lineTnx.Debit = line.AmountNet + line.LandedCostShare
					lineTnx.TenantId = invoice.TenantId
					lineTnx.BookID = invoice.BookId
					lineTnx.ExtraAccountID = uint64(line.Product.ExtraAccount.Code)
					lineTnx.Memo = fmt.Sprintf("فاکتور خرید  شماره %d کالا/خدمات: %s %s", invoice.ID, line.Product.Code, line.Product.Title)
					journal.Transactions = append(journal.Transactions, lineTnx)
				} else {
					if line.Product.IsService {
						pendingServiceAmount += line.AmountNet
					} else {
						pendingGoodsAmount += line.AmountNet + line.LandedCostShare
					}
				}
			}
		}

		//goods
		if pendingGoodsAmount > 0 {

			goodsTnx.DefaultAccountID = config.GoodsAccountCode
			goodsTnx.Debit = pendingGoodsAmount
			goodsTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			goodsTnx.Memo = fmt.Sprintf("فاکتور خرید شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, goodsTnx)
		}

		//services
		if pendingServiceAmount > 0 {

			servicesTnx.DefaultAccountID = config.ServicesAccountCode
			servicesTnx.Debit = pendingServiceAmount
			servicesTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			servicesTnx.Memo = fmt.Sprintf("فاکتور خرید شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, servicesTnx)
		}

		//tax
		if invoice.TaxAmount > 0 {
			taxTnx.DefaultAccountID = config.TaxAccountCode
			taxTnx.Debit = invoice.TaxAmount
			taxTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			taxTnx.Memo = fmt.Sprintf("فاکتور خرید شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, taxTnx)
		}

		//person
		personTnx.DefaultAccountID = uint64(setting.PayableAccountCode)
		personTnx.Credit = invoice.Amount
		personTnx.TenantId = invoice.TenantId

		personTnx.ExtraAccountID = uint64(person.Code)
		personTnx.Memo = fmt.Sprintf("فاکتور خرید شماره %d", invoice.ID)
		journal.Transactions = append(journal.Transactions, personTnx)

		//discount
		if invoice.DiscountAmount > 0 {
			discountTnx.DefaultAccountID = config.DiscountAccountCode
			discountTnx.Credit = invoice.DiscountAmount
			discountTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			discountTnx.Memo = fmt.Sprintf("فاکتور خرید شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, discountTnx)
		}

		break
	case models.InvoiceTypeReturnPurchase:
		//person
		personTnx.DefaultAccountID = uint64(setting.PayableAccountCode)
		personTnx.Debit = invoice.Amount
		personTnx.TenantId = invoice.TenantId

		personTnx.ExtraAccountID = uint64(person.Code)
		personTnx.Memo = fmt.Sprintf("فاکتور برگشت از خرید شماره %d", invoice.ID)
		journal.Transactions = append(journal.Transactions, personTnx)

		//discount
		if invoice.DiscountAmount > 0 {
			discountTnx.DefaultAccountID = config.DiscountAccountCode
			discountTnx.Debit = invoice.DiscountAmount
			discountTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			discountTnx.Memo = fmt.Sprintf("فاکتور برگشت از خرید شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, discountTnx)
		}

		pendingServiceAmount := float64(0)
		pendingGoodsAmount := float64(0)
		for _, line := range invoice.Lines {
			if line.AmountNet > 0 {
				if line.Product != nil && line.Product.ExtraAccountID > 0 {
					creditAccount := config.GoodsAccountCode
					if line.Product.IsService {
						creditAccount = config.ServicesAccountCode
					}
					lineTnx := &models.Transaction{}
					lineTnx.DefaultAccountID = creditAccount
					lineTnx.Credit = line.AmountNet
					lineTnx.TenantId = invoice.TenantId
					lineTnx.BookID = invoice.BookId
					lineTnx.ExtraAccountID = uint64(line.Product.ExtraAccount.Code)
					lineTnx.Memo = fmt.Sprintf("فاکتور برگشت از خرید شماره %d کالا/خدمات: %s %s", invoice.ID, line.Product.Code, line.Product.Title)
					journal.Transactions = append(journal.Transactions, lineTnx)
				} else {
					if line.Product.IsService {
						pendingServiceAmount += line.AmountNet
					} else {
						pendingGoodsAmount += line.AmountNet
					}
				}
			}
		}

		//goods
		if pendingGoodsAmount > 0 {

			goodsTnx.DefaultAccountID = config.GoodsAccountCode
			goodsTnx.Credit = pendingGoodsAmount
			goodsTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			goodsTnx.Memo = fmt.Sprintf("فاکتور برگشت از خرید شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, goodsTnx)
		}

		//services
		if pendingServiceAmount > 0 {

			servicesTnx.DefaultAccountID = config.ServicesAccountCode
			servicesTnx.Credit = pendingServiceAmount
			servicesTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			servicesTnx.Memo = fmt.Sprintf("فاکتور برگشت از خرید شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, servicesTnx)
		}

		//tax
		if invoice.TaxAmount > 0 {
			taxTnx.DefaultAccountID = config.TaxAccountCode
			taxTnx.Credit = invoice.TaxAmount
			taxTnx.TenantId = invoice.TenantId
			//personTnx.ExtraAccountID = invoice.PersonId
			taxTnx.Memo = fmt.Sprintf("فاکتور برگشت از خرید شماره %d", invoice.ID)
			journal.Transactions = append(journal.Transactions, taxTnx)
		}

		break
	case models.InvoiceTypePerSale:
		journal = nil
		break
	}

	return nil, journal
}

func (s *InvoiceService) GetLedgerReport(model dtos.InvoiceLedgerInputDto) (*commons.ResultSet, error) {

	var result dtos.InvoiceLedgerOutputDto
	resultSet := commons.ResultSet{}
	var filters []commons.Filtering
	tx := schemaHelper.Start(s.DB, model.TenantId)

	queryStr := `Select i.date_time as date_time,
	    ex.code as person_code,
        ex.name as person_name,
        p.id as product_id,
        p.title as product_name,
        l.quantity_unit as unit_quantity,
		pu.id as unit_id,
        pu.name as unit_name,
        l.unit_price as unit_price,
        l.quantity_big_unit as big_unit_quantity,
        bpu.name as big_unit_name,
        l.big_unit_price as big_unit_price,
        l.unit_ratio as unit_ratio,
        l.quantity as quantity,
        l.before_discount_amount as amount_before,
        l.discount_amount as amount_discount,
        l.after_discount_amount as amount_after,
        l.tax_amount as amount_tax,
        l.amount as amount,
        l.invoice_id as invoice_id,
        i.invoice_type as invoice_type,
        i.description as description,
    i.date_time as datetime,
    i.ref_number as ref_number,
    i.contact_name as contact_name,
    i.contact_phone as contact_phone,
    i.payed_amount as payed_amount,
    i.is_cleared as is_cleared,
	i.warehouse_id as warehouse_id,
	w.name as warehouse_name,
	i.journal_id as journal_id
    from "invoice_lines" as l
	left join  "products" p on p.id = l.product_id 
	left join "product_units" pu on pu.id = l.unit_id
	left join "product_units" bpu on bpu.id = l.big_unit_id
	left join "invoices" i on i.id = l.invoice_id
	left join "extra_accounts" ex on ex.id = i.person_id 
    left join "warehouses" w on w.id = i.warehouse_id
    where l.book_id = @BookId and l.deleted_at is null `

	countQueryStr := `Select
    count(*)
    from "invoice_lines" as l
	left join  "products" p on p.id = l.product_id 
	left join "product_units" pu on pu.id = l.unit_id
	left join "product_units" bpu on bpu.id = l.big_unit_id
	left join "invoices" i on i.id = l.invoice_id
	left join "extra_accounts" ex on ex.id = i.person_id 
    where l.book_id = @BookId and l.deleted_at is null `

	if model.PersonId > 0 {
		queryStr += " and ex.id = @PersonId "
		countQueryStr += " and ex.id = @PersonId "
		filters = append(filters, commons.Filtering{FieldName: "person_id", Value: model.PersonId, Operator: "eq"})
	}

	if model.ProductId > 0 {
		queryStr += " and l.product_id = @ProductId "
		countQueryStr += " and l.product_id = @ProductId "
		filters = append(filters, commons.Filtering{FieldName: "product_id", Value: model.ProductId, Operator: "eq"})
	}

	if model.InvoiceType > 0 {
		queryStr += " and i.invoice_type = @InvoiceType "
		countQueryStr += " and i.invoice_type = @InvoiceType "
		filters = append(filters, commons.Filtering{FieldName: "invoice_type", Value: model.InvoiceType, Operator: "eq"})
	}
	if model.FromDate != nil && model.ToDate != nil {
		queryStr += " and i.date_time::date >= @FromDate and i.date_time::date <= @ToDate"
		countQueryStr += " and i.date_time::date >= @FromDate and i.date_time::date <= @ToDate"
		filters = append(filters, commons.Filtering{FieldName: "date_time", Value: []*time.Time{model.FromDate, model.ToDate}, Operator: "bt"})
	}

	if strings.Trim(model.Description, " ") != "" {
		queryStr += fmt.Sprintf(" and i.description like '%%%s%%'", model.Description)
		countQueryStr += fmt.Sprintf(" and i.description like '%%%s%%'", model.Description)
		filters = append(filters, commons.Filtering{FieldName: "description", Value: model.Description, Operator: "cn"})

	}

	var p = commons.Pagination{}
	var total int64
	err := tx.Raw(countQueryStr, model).Scan(&total).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return &resultSet, err
	}
	var pagination = p.Paginate(uint(total), uint(model.PerPage), uint(model.Page))

	queryStr += " order by i.id desc, i.date_time desc"

	if model.IgnorePagination == false {
		//tx = tx.Offset(int(pagination.GetOffset())).Limit(int(pagination.PerPage))
		queryStr += fmt.Sprintf(" LIMIT %d OFFSET %d ", pagination.PerPage, pagination.GetOffset())
	}
	resultSet.Pagination = &p

	query := tx.Raw(queryStr, model)
	resultSet.Filters = &filters
	err = query.Scan(&result).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return &resultSet, err
	} else {
		schemaHelper.Commit(tx)
		resultSet.Data = result
		return &resultSet, nil
	}
}

// GetListExcelReport generates excel report for invoices list.
func (*InvoiceService) GetListExcelReport(data *[]models.Invoice) ([]byte, error) {

	f := excelize.NewFile()
	sheetName := "Sheet1"

	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	cols := [11]string{
		"شناسه",
		"سریال",
		"شناسه سند",
		"تاریخ",
		"شرح",
		"شخص",
		"تخقیف",
		"مالیات",
		"مبلغ کل",
		"پرداخت شده",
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
		"I1": cols[8],
		"J1": cols[9],
		"K1": cols[10],
	}

	style, err := f.NewStyle(config.ExcelReportHeaderStyle)
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "K1", style)
	}

	for k, v := range columns {
		f.SetCellValue(sheetName, k, v)
	}

	i := 1
	for _, record := range *data {

		i++
		person := ""

		if record.Person != nil {
			person = record.Person.Name
		}
		result := map[string]interface{}{
			fmt.Sprintf("A%d", i): record.ID,
			fmt.Sprintf("B%d", i): record.Serial,
			fmt.Sprintf("C%d", i): record.JournalId,
			fmt.Sprintf("D%d", i): ptime.New(*record.DateTime).Format(config.JalaliDateTimeFormat),
			fmt.Sprintf("E%d", i): record.Description,
			fmt.Sprintf("F%d", i): person,
			fmt.Sprintf("G%d", i): record.DiscountAmount,
			fmt.Sprintf("H%d", i): record.TaxAmount,
			fmt.Sprintf("I%d", i): record.Amount,
			fmt.Sprintf("J%d", i): record.PayedAmount,
			fmt.Sprintf("K%d", i): record.Amount - record.PayedAmount,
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

// GetLedgerExcelReport
func (s *InvoiceService) GetLedgerExcelReport(data dtos.InvoiceLedgerOutputDto) ([]byte, error) {

	f := excelize.NewFile()
	sheetName := "Sheet1"

	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	cols := [13]string{
		"شناسه فاکتور",
		"تاریخ",
		"نوع",
		"کالا",
		"شخص",
		"انبار",
		"شرح",
		"تعداد",
		"نام واحد",
		"مبلغ واحد",
		"تخفیف",
		"مالیات",
		"مبلغ",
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
		"I1": cols[8],
		"J1": cols[9],
		"K1": cols[10],
		"L1": cols[11],
		"M1": cols[12],
	}

	style, err := f.NewStyle(config.ExcelReportHeaderStyle)
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "L1", style)
	}

	for k, v := range columns {
		f.SetCellValue(sheetName, k, v)
	}

	i := 1
	for _, record := range data {
		i++
		result := map[string]interface{}{
			fmt.Sprintf("A%d", i): record.InvoiceId,
			fmt.Sprintf("B%d", i): ptime.New(*record.Datetime).Format(config.JalaliDateTimeFormat),
			fmt.Sprintf("C%d", i): s.GetInvoiceTypeDescription(record.InvoiceType),
			fmt.Sprintf("D%d", i): record.ProductName,
			fmt.Sprintf("E%d", i): record.PersonName,
			fmt.Sprintf("F%d", i): record.WarehouseName,
			fmt.Sprintf("G%d", i): record.Description,
			fmt.Sprintf("H%d", i): record.Quantity,
			fmt.Sprintf("I%d", i): record.BigUnitName,
			fmt.Sprintf("J%d", i): record.UnitPrice,
			fmt.Sprintf("K%d", i): record.AmountDiscount,
			fmt.Sprintf("L%d", i): record.AmountTax,
			fmt.Sprintf("M%d", i): record.Amount,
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

func (*InvoiceService) GetInvoiceTypeDescription(invoiceType models.InvoiceType) string {

	invoiceTypeStr := ""

	switch invoiceType {

	case models.InvoiceTypeSale:
		invoiceTypeStr = "فاکتور فروش"
		break

	case models.InvoiceTypePerSale:
		invoiceTypeStr = "فاکتور قبل از فروش"
		break

	case models.InvoiceTypePurchase:
		invoiceTypeStr = "فاکتور خرید"
		break

	case models.InvoiceTypeReturnPurchase:
		invoiceTypeStr = "فاکتور بازگشت از خرید"
		break

	case models.InvoiceTypeReturnSale:
		invoiceTypeStr = "فاکتور بازگشت از فروش"
		break
	}

	return invoiceTypeStr
}

var (
	ErrInvoiceHasAllocations = errors.New("invoice is settled by payment allocations; remove the allocations first")
	ErrInvoiceLinkedToOrder  = errors.New("invoice was created from an order; undo the order conversion first")
)
