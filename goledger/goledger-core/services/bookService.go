package services

import (
	"fmt"
	"goledger/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
)

type BookService struct {
	DB *gorm.DB
}

func NewBookService(db *gorm.DB) *BookService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}

	}
	//.Session(&gorm.Session{PrepareStmt: true})
	return &BookService{DB: db}
}

// This function reads the Book model from the input and stores it in the database.
func (bookService *BookService) Create(book models.Book, tenantId int64) (*models.Book, error) {

	tx := schemaHelper.Start(bookService.DB, tenantId)

	//booksTbl := utils.GetTableSchema(tenantId, tables.Books)
	book.Status = enums.BookStatuses().ACTIVE
	book.StartDate = book.StartDate.UTC()
	book.EndDate = book.EndDate.UTC()
	book.PeriodState = "opening"
	openingDate := book.StartDate
	book.OpeningDate = &openingDate

	err := tx.Model(&models.Book{}).Create(&book).Error
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}

	openingJournal := &models.Journal{
		BookID:      book.ID,
		IsAutomatic: false,
		Type:        enums.JournalTypes().StartJournal,
		Approved:    true,
		Datetime:    &book.StartDate,
		Seq:         1,
		Status:      enums.JournalStatuses().ACCEPTED,
		Memo:        fmt.Sprintf("سند افتتاحیه %s", book.Name),
	}

	err = tx.Model(&models.Journal{}).Create(openingJournal).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &book, nil
}

// This function finds Book by given id and returns funded Book
func (bookService *BookService) FindById(id uint64, tenantId int64) *models.Book {
	//db := bookService.DB
	book := models.Book{}
	//booksTbl := utils.GetTableSchema(tenantId, tables.Books)
	tx := schemaHelper.Start(bookService.DB, tenantId)
	err := tx.Model(&models.Book{}).Where("id=?", id).Find(&book).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil
	}
	schemaHelper.Commit(tx)
	return &book
}

/*
*
remove Book from database by given book id
If the Book is deleted, code 1 will be returned. Otherwise, code 0 will be returned
*/
func (bookService *BookService) DeleteById(id uint, tenantId int) int {
	db := bookService.DB
	booksTbl := utils.GetTableSchema(int64(tenantId), tables.Books)
	return int(db.Table(booksTbl).Where("id=?", id, tenantId).Delete(models.Book{}).RowsAffected)
}

// This function returns array of books
func (bookService *BookService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	//var books []models.Book
	//db := bookService.DB
	schema := utils.GetSchemaPrefix(int64(tenantId))
	params := &helpers.FindAllParams{
		TenantId: tenantId,
		Model:    &models.Book{},
		Db:       bookService.DB,
		Schema:   schema,
		Page:     page,
		PerPage:  perPage,
		OrderBy:  orderBy,
		Filters:  filters,
	}
	resultSet := helpers.FindAllGeneric(params)

	return resultSet
}

// This function updates the given Book
func (bookService *BookService) Update(book *models.Book, tenantId int64) (*models.Book, error) {
	db := bookService.DB
	current := bookService.FindById(book.ID, tenantId)
	if current == nil || current.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	book.PeriodState = current.PeriodState
	book.OpeningDate = current.OpeningDate
	book.StartDate = book.StartDate.UTC()
	book.EndDate = book.EndDate.UTC()
	booksTbl := utils.GetTableSchema(tenantId, tables.Books)
	query := db.Table(booksTbl).Where("id=?", book.ID).Select("*").Updates(&book)
	if query.Error != nil {
		return nil, query.Error
	}
	return book, nil
}
