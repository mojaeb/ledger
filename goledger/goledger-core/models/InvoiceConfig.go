package models

type InvoiceConfig struct {
	Model
	Name                        string              `json:"name" gorm:"type:varchar(256)"`
	IsCash                      bool                `json:"is_cash"`
	InventorySheetType          *InventorySheetType `json:"inventory_sheet_type" gorm:"foreignKey:InventorySheetTypeId"`
	InventorySheetTypeId        uint64              `json:"inventory_sheet_type_id"`
	FooterMessage               string              `json:"footer_message"`
	DecimalRoundType            DecimalRoundType    `json:"decimal_round_type" gorm:"default:1"`
	InvoiceType                 InvoiceType         `json:"invoice_type"`
	IsDefault                   bool                `json:"is_default"`
	InvoiceTitle                string              `json:"invoice_title" gorm:"type:varchar(512)"`
	PaymentType                 PaymentType         `json:"payment_type"`
	DefaultCashExtraAccountCode uint64              `json:"default_cash_extra_account_code"`
	DiscountAccountCode         uint64              `json:"discount_account_code"`
	TaxAccountCode              uint64              `json:"tax_account_code"`
	ServicesAccountCode         uint64              `json:"services_account_code"`
	//ServicesReturnAccountCode   uint64              `json:"services_return_account_code"`
	GoodsAccountCode uint64 `json:"goods_account_code"`
	//	GoodsReturnAccountCode      uint64              `json:"goods_return_account_code"`
	InsertJournal bool `json:"insert_journal"`
}

type DecimalRoundType int

const (
	DecimalRoundNone     DecimalRoundType = 1
	DecimalRoundRound    DecimalRoundType = 2
	DecimalRoundTruncate DecimalRoundType = 3
)
