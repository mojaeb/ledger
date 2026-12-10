package models

import "time"

// Installment contract directions and statuses
const (
	InstallmentReceivable = "receivable" // فروش اقساطی: the customer pays us
	InstallmentPayable    = "payable"    // خرید اقساطی: we pay the supplier

	InstallmentActive    = "active"
	InstallmentCompleted = "completed"

	InstallmentItemPending       = "pending"
	InstallmentItemPartiallyPaid = "partially_paid"
	InstallmentItemPaid          = "paid"

	// computed (never stored) item statuses
	InstallmentItemNotDue  = "not_due"
	InstallmentItemDueNow  = "due"
	InstallmentItemOverdue = "overdue"
)

// InstallmentContract is the settlement plan of a credit sale/purchase. It never replaces the invoice
// journal: the person is already debited/credited by the invoice; the contract only plans and tracks payments.
// Interest, when present, is booked once as its own journal at creation.
type InstallmentContract struct {
	Model
	Direction       string             `json:"direction" gorm:"type:varchar(20);not null;index"`
	PersonId        uint64             `json:"person_id" gorm:"not null;index"`
	InvoiceId       uint64             `json:"invoice_id,omitempty" gorm:"index"`
	TotalAmount     float64            `json:"total_amount"`
	DownPayment     float64            `json:"down_payment"`
	Count           int                `json:"count"`
	IntervalDays    int                `json:"interval_days"`
	InterestPercent float64            `json:"interest_percent"`
	InterestMethod  string             `json:"interest_method" gorm:"type:varchar(20);default:total"`
	InterestAmount  float64            `json:"interest_amount"`
	PenaltyDaily    float64            `json:"penalty_daily_percent"` // late penalty, percent of the unpaid amount per day
	StartDate       *time.Time         `json:"start_date"`            // due date of the first installment
	Status          string             `json:"status" gorm:"type:varchar(20);default:active;index"`
	CarryOver       bool               `json:"carry_over" gorm:"default:true"` // overpayment moves to the next installment
	JournalId       uint64             `json:"journal_id,omitempty"`           // interest journal
	Description     string             `json:"description"`
	Items           []*InstallmentItem `json:"items" gorm:"foreignKey:ContractId"`
	BookId          uint64             `json:"book_id" gorm:"index"`
	Version         int                `json:"version" gorm:"default:1"`
}

// InstallmentItem is one installment. Amount + PenaltyAmount is what is due; PaidAmount what was settled.
type InstallmentItem struct {
	Model
	ContractId    uint64     `json:"contract_id" gorm:"not null;index;uniqueIndex:ux_installment_seq"`
	Seq           int        `json:"seq" gorm:"not null;uniqueIndex:ux_installment_seq"`
	DueDate       *time.Time `json:"due_date" gorm:"index"`
	Amount        float64    `json:"amount"`
	PaidAmount    float64    `json:"paid_amount"`
	PenaltyAmount float64    `json:"penalty_amount"`
	Status        string     `json:"status" gorm:"type:varchar(20);default:pending;index"`
	BookId        uint64     `json:"book_id" gorm:"index"`
	// ComputedStatus is derived from dates and amounts when listing (not stored).
	ComputedStatus string `json:"computed_status,omitempty" gorm:"-"`
	DaysLate       int    `json:"days_late,omitempty" gorm:"-"`
}

// InstallmentPayment links a payment/receipt (phase 3) to the installments it settled.
type InstallmentPayment struct {
	Model
	ItemId    uint64  `json:"item_id" gorm:"not null;index"`
	PaymentId uint64  `json:"payment_id" gorm:"not null;index"`
	Amount    float64 `json:"amount" gorm:"not null"`
	BookId    uint64  `json:"book_id" gorm:"index"`
}
