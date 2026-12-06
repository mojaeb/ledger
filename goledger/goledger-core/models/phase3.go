package models

import "time"

// PaymentAllocation settles (part of) an invoice with (part of) a payment/receipt.
// A payment can be split between several invoices and an invoice can be settled by several payments.
type PaymentAllocation struct {
	Model
	PaymentId uint64  `json:"payment_id" gorm:"not null;index;uniqueIndex:ux_payment_allocation"`
	InvoiceId uint64  `json:"invoice_id" gorm:"not null;index;uniqueIndex:ux_payment_allocation"`
	Amount    float64 `json:"amount" gorm:"not null"`
	BookId    uint64  `json:"book_id" gorm:"index"`
}

// BankFee is a standalone bank fee: debit fee expense / credit the bank account.
type BankFee struct {
	Model
	BankExtraAccountId uint64     `json:"bank_extra_account_id" gorm:"not null;index"`
	DateTime           *time.Time `json:"date_time"`
	Amount             float64    `json:"amount" gorm:"not null"`
	Description        string     `json:"description"`
	JournalId          uint64     `json:"journal_id,omitempty"`
	BookId             uint64     `json:"book_id" gorm:"index"`
}

// ChequePrintTemplate stores where every field is printed on the cheque leaf of a bank (millimetres).
type ChequePrintTemplate struct {
	Model
	BankName  string  `json:"bank_name" gorm:"type:varchar(100);not null;index"`
	WidthMm   float64 `json:"width_mm"`
	HeightMm  float64 `json:"height_mm"`
	Fields    string  `json:"fields" gorm:"type:text"` // JSON: {"amount_digits":{"x":..,"y":..,"font_size":..}, ...}
	IsDefault bool    `json:"is_default" gorm:"default:false"`
}

// PosDevice is a card reader (merchant) bound to a bank account and a clearing account.
type PosDevice struct {
	Model
	Title               string `json:"title" gorm:"type:varchar(100);not null"`
	BankExtraAccountId  uint64 `json:"bank_extra_account_id" gorm:"not null;index"`
	MerchantId          string `json:"merchant_id" gorm:"type:varchar(50)"`
	TerminalId          string `json:"terminal_id" gorm:"type:varchar(50)"`
	ClearingAccountCode uint64 `json:"clearing_account_code"`
	BookId              uint64 `json:"book_id" gorm:"index"`
}

// PosSettlement moves the clearing balance to the bank once the PSP deposits the money:
// debit bank (amount - fee) and fee expense (fee) / credit the POS clearing account (amount).
type PosSettlement struct {
	Model
	PosDeviceId uint64     `json:"pos_device_id" gorm:"not null;index"`
	DateTime    *time.Time `json:"date_time"`
	Amount      float64    `json:"amount" gorm:"not null"`
	Fee         float64    `json:"fee"`
	JournalId   uint64     `json:"journal_id,omitempty"`
	BookId      uint64     `json:"book_id" gorm:"index"`
}
