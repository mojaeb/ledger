package parsers

import (
	"encoding/json"
	"fmt"
	"github.com/PaesslerAG/gval"
	"github.com/pkg/errors"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/utils"
	"gorm.io/gorm"
	"strconv"
	"strings"
)

type TemplateParser struct {
	template models.Template
}

func (parser *TemplateParser) SetTemplate(template *models.Template) {
	parser.template = *template
}

func (parser *TemplateParser) GetTemplate() *models.Template {
	return &parser.template
}

func (parser *TemplateParser) Parse(input *models.TemplateData, journal *models.Journal, db *gorm.DB) (*models.Journal, error) {

	tables := enums.NewTables()

	if journal == nil {
		journal = &models.Journal{
			Status:       enums.JournalStatuses().PENDING,
			Approved:     true,
			Datetime:     &input.Datetime,
			Memo:         input.Memo,
			BookID:       input.BookID,
			Transactions: make([]*models.Transaction, 0, len(parser.template.Keys)),
		}
	}
	//var variables map[string]interface{}
	variables := make(map[string]interface{}, len(input.Params))
	for _, param := range input.Params {
		f, err := strconv.ParseFloat(param.Value, 64)
		if err == nil {
			variables[param.Name] = f
		} else {
			variables[param.Name] = param.Value
		}

	}

	for _, key := range parser.template.Keys {
		if key.Account == nil {
			err := errors.New("Account object is nil in template key")
			utils.Log("error", err.Error())
			return nil, err
		}
		if key.Account.HasChildren || key.Account.IsRoot {
			err := errors.New("can not insert transaction for accounts that has children or is in root level.")
			utils.Log("error", err.Error())
			return nil, err
		}

		txn := &models.Transaction{
			Datetime:         &input.Datetime,
			Approved:         true,
			BookID:           input.BookID,
			GeneralAccountID: key.Account.ParentID,
			DefaultAccountID: key.AccountID,
			TemplateId:       parser.template.ID,
		}

		if journal != nil {
			txn.BookID = journal.BookID
		}

		date := txn.Datetime.UTC()
		txn.Datetime = &date

		var amount float64 = 0.0

		//calculate amount
		if key.Formula != "" {
			a, err := gval.Evaluate(key.Formula, variables)
			if err != nil {
				utils.Log("error", err.Error())
				return nil, err
			} else {
				amount = a.(float64)
			}

		} else {
			found := false
			for _, param := range input.Params {

				if param.Name == key.AmountKey {
					f, err := strconv.ParseFloat(param.Value, 64)
					if err == nil {
						amount = f
						found = true
					} else {
						utils.Log("error", err.Error())
						return nil, err
					}
				}
			}

			if !found {
				f, err := strconv.ParseFloat(key.AmountKey, 64)
				if err != nil {
					utils.Log("error", err.Error())
					return nil, err
				}
				amount = f
			}
		}

		// determine debit/credit
		if strings.ToLower(key.Effect) == enums.TemplateKeyEffectTypes().CREDIT {
			txn.Credit = amount
		} else {
			txn.Debit = amount
		}

		// parse meta object and set it into the transaction if exists
		if key.MetaKey != "" {

			for _, param := range input.Params {
				if param.Name == key.MetaKey {
					//metadata := models.JSONB(param.Value)
					json.Unmarshal([]byte(param.Value), txn.Meta)
				}
			}
		}

		// fill Extra Account id into transaction id exists
		if key.ExtraAccountKey != "" {
			found := false
			for _, param := range input.Params {
				if param.Name == key.ExtraAccountKey {

					extraAccount := models.ExtraAccount{}
					db.Table(utils.GetTableSchema(key.TenantId, tables.ExtraAccounts)).Where("id=?", param.Value).Find(&extraAccount)
					if extraAccount.ID == 0 {
						return nil, errors.New(fmt.Sprintf("extra account with code {%s} dos not exists", param.Value))
					} else {
						txn.ExtraAccountID = extraAccount.ID
						found = true
					}

					f, err := strconv.ParseUint(param.Value, 10, 32)
					if err == nil {
						txn.ExtraAccountID = f
						found = true
					} else {
						utils.Log("error", err.Error())
						return nil, err
					}
				}
			}
			if !found {
				id, err := strconv.ParseUint(key.ExtraAccountKey, 10, 32)
				if err != nil {
					utils.Log("error", err.Error())
					return nil, err
				}
				txn.ExtraAccountID = id
			}
		}

		//append transaction to journal
		journal.Transactions = append(journal.Transactions, txn)
	}
	return journal, nil
}
