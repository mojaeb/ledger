package models

import "time"

// Reminder types
const (
	ReminderChequeReceivable = "cheque_receivable"
	ReminderChequePayable    = "cheque_payable"
	ReminderInstallment      = "installment"
	ReminderNote             = "note"
	ReminderInvoiceReceivable = "invoice_receivable"
	ReminderInvoicePayable    = "invoice_payable"
	ReminderBirthday          = "birthday"

	ReminderOpen    = "open"
	ReminderDone    = "done"
	ReminderSnoozed = "snoozed"
)

// Reminder is generated from cheques, installments and notes. Key makes generation idempotent: the same
// source with the same due date never creates a second reminder. Username is empty for reminders shared by
// the whole company and set for personal ones (notes).
type Reminder struct {
	Model
	Type        string     `json:"type" gorm:"type:varchar(30);not null;index"`
	Key         string     `json:"key" gorm:"type:varchar(120);not null;uniqueIndex"`
	RefTable    string     `json:"ref_table" gorm:"type:varchar(40)"`
	RefId       uint64     `json:"ref_id" gorm:"index"`
	DueDate     *time.Time `json:"due_date" gorm:"index"`
	Message     string     `json:"message"`
	Status      string     `json:"status" gorm:"type:varchar(10);default:open;index"`
	SnoozeUntil *time.Time `json:"snooze_until,omitempty"`
	Username    string     `json:"username,omitempty" gorm:"type:varchar(150);index"`
	BookId      uint64     `json:"book_id" gorm:"index"`
	// ComputedStatus is "overdue", "today" or "upcoming" relative to now (not stored).
	ComputedStatus string `json:"computed_status,omitempty" gorm:"-"`
}

// Note is a personal memo that can raise a reminder.
type Note struct {
	Model
	Username string     `json:"username" gorm:"type:varchar(150);not null;index"`
	Title    string     `json:"title" gorm:"type:varchar(200);not null"`
	Body     string     `json:"body" gorm:"type:text"`
	RemindAt *time.Time `json:"remind_at,omitempty" gorm:"index"`
	Done     bool       `json:"done" gorm:"default:false"`
	BookId   uint64     `json:"book_id" gorm:"index"`
}

// UserSetting is a per-user key/value preference (theme, default date range, shortcuts, ...).
type UserSetting struct {
	Model
	Username string `json:"username" gorm:"type:varchar(150);not null;uniqueIndex:ux_user_setting"`
	Key      string `json:"key" gorm:"type:varchar(80);not null;uniqueIndex:ux_user_setting"`
	Value    string `json:"value" gorm:"type:text"`
}

// UserDashboard stores the widget layout of one user as JSON.
type UserDashboard struct {
	Model
	Username string `json:"username" gorm:"type:varchar(150);not null;uniqueIndex"`
	Layout   string `json:"layout" gorm:"type:text"`
}

// BackupFile records a database backup file kept on the server.
type BackupFile struct {
	Model
	Name      string `json:"name" gorm:"type:varchar(120);not null;uniqueIndex"`
	SizeBytes int64  `json:"size_bytes"`
	Kind      string `json:"kind" gorm:"type:varchar(10);default:manual"` // manual | auto
}
