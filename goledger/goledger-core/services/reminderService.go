package services

import (
	"errors"
	"fmt"
	"time"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrInvalidReminder = errors.New("invalid reminder request")

// ReminderService builds reminders from cheques, installments and notes. There is no background scheduler in
// the application, so generation is idempotent and runs whenever the reminders are listed.
type ReminderService struct {
	DB *gorm.DB
}

func NewReminderService(db *gorm.DB) *ReminderService {
	return &ReminderService{DB: db}
}

type reminderSource struct {
	Kind     string
	Table    string
	ID       uint64
	Due      time.Time
	Message  string
	Username string
}

// Generate creates the missing reminders inside the window and closes reminders whose source is no longer
// pending (cheque passed/returned/deleted, installment paid, note done). It returns how many were created.
func (s *ReminderService) Generate(tenantID int64, bookID uint64, now time.Time, w ReminderWindow) (int64, error) {
	from, to := w.Bounds(now)
	tx := schemaHelper.Start(s.DB, tenantID)
	var sources []reminderSource

	var cheques []models.Cheque
	if err := tx.Where("book_id = ? AND cheque_status IN ? AND cheque_due_date >= ? AND cheque_due_date < ?",
		bookID, []int{models.ChequeReceived, models.ChequeTransferedToBank}, from, to.AddDate(0, 0, 1)).Find(&cheques).Error; err != nil {
		schemaHelper.Rollback(tx)
		return 0, err
	}
	for _, c := range cheques {
		if c.ChequeDueDate == nil {
			continue
		}
		kind, text := models.ReminderChequeReceivable, "سررسید چک دریافتنی"
		if c.ChequeType == models.PayableCheque {
			kind, text = models.ReminderChequePayable, "سررسید چک پرداختنی"
		}
		sources = append(sources, reminderSource{Kind: kind, Table: "cheques", ID: c.ID, Due: *c.ChequeDueDate,
			Message: fmt.Sprintf("%s شماره %s به مبلغ %s", text, c.ChequeNumber, GroupDigits(int64(c.Amount)))})
	}

	type itemRow struct {
		ID        uint64
		DueDate   time.Time
		Amount    float64
		Paid      float64
		Seq       int
		Direction string
	}
	var items []itemRow
	if err := tx.Raw(`SELECT i.id AS id, i.due_date AS due_date, i.amount AS amount, i.paid_amount AS paid, i.seq AS seq, c.direction AS direction
		FROM installment_items i JOIN installment_contracts c ON c.id = i.contract_id AND c.deleted_at IS NULL
		WHERE i.deleted_at IS NULL AND i.book_id = ? AND c.status = ? AND i.status <> ? AND i.due_date >= ? AND i.due_date < ?`,
		bookID, models.InstallmentActive, models.InstallmentItemPaid, from, to.AddDate(0, 0, 1)).Scan(&items).Error; err != nil {
		schemaHelper.Rollback(tx)
		return 0, err
	}
	for _, it := range items {
		who := "دریافت قسط"
		if it.Direction == models.InstallmentPayable {
			who = "پرداخت قسط"
		}
		sources = append(sources, reminderSource{Kind: models.ReminderInstallment, Table: "installment_items", ID: it.ID, Due: it.DueDate,
			Message: fmt.Sprintf("سررسید %s شماره %d، مانده %s", who, it.Seq, GroupDigits(int64(AddPayed(it.Amount, -it.Paid))))})
	}

	var notes []models.Note
	if err := tx.Where("book_id = ? AND done = ? AND remind_at >= ? AND remind_at < ?", bookID, false, from, to.AddDate(0, 0, 1)).Find(&notes).Error; err != nil {
		schemaHelper.Rollback(tx)
		return 0, err
	}
	for _, n := range notes {
		if n.RemindAt == nil {
			continue
		}
		sources = append(sources, reminderSource{Kind: models.ReminderNote, Table: "notes", ID: n.ID, Due: *n.RemindAt, Message: n.Title, Username: n.Username})
	}

	// unsettled invoices with a due date (sale = receivable, purchase = payable)
	var invoices []models.Invoice
	if err := tx.Where("book_id = ? AND amount > payed_amount AND invoice_type IN ? AND due_date >= ? AND due_date < ?",
		bookID, []models.InvoiceType{models.InvoiceTypeSale, models.InvoiceTypePurchase}, from, to.AddDate(0, 0, 1)).Find(&invoices).Error; err != nil {
		schemaHelper.Rollback(tx)
		return 0, err
	}
	for _, inv := range invoices {
		if inv.DueDate == nil {
			continue
		}
		kind, text := models.ReminderInvoiceReceivable, "سررسید وصول فاکتور فروش"
		if inv.InvoiceType == models.InvoiceTypePurchase {
			kind, text = models.ReminderInvoicePayable, "سررسید پرداخت فاکتور خرید"
		}
		sources = append(sources, reminderSource{Kind: kind, Table: "invoices", ID: inv.ID, Due: *inv.DueDate,
			Message: fmt.Sprintf("%s شماره %d، مانده %s", text, inv.Serial, GroupDigits(int64(AddPayed(inv.Amount, -inv.PayedAmount))))})
	}

	// birthdays of persons: only the next occurrence inside the look-ahead window
	var people []models.ExtraAccount
	if err := tx.Select("id", "name", "birth_date").Where("birth_date IS NOT NULL").Find(&people).Error; err != nil {
		schemaHelper.Rollback(tx)
		return 0, err
	}
	for _, p := range people {
		if p.BirthDate == nil {
			continue
		}
		next := NextBirthday(*p.BirthDate, now)
		if next.After(to) {
			continue
		}
		sources = append(sources, reminderSource{Kind: models.ReminderBirthday, Table: "extra_accounts", ID: p.ID, Due: next,
			Message: fmt.Sprintf("تولد %s", p.Name)})
	}

	var created int64
	for _, src := range sources {
		due := dateOnly(src.Due)
		r := models.Reminder{Type: src.Kind, Key: BuildReminderKey(src.Kind, src.Table, src.ID, src.Due), RefTable: src.Table, RefId: src.ID,
			DueDate: &due, Message: src.Message, Status: models.ReminderOpen, Username: src.Username, BookId: bookID}
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&r)
		if res.Error != nil {
			schemaHelper.Rollback(tx)
			return 0, res.Error
		}
		created += res.RowsAffected
	}

	// close reminders whose source is gone or finished, so the list never shows ghosts
	closers := []string{
		`UPDATE reminders SET status = 'done' WHERE status IN ('open','snoozed') AND type IN ('invoice_receivable','invoice_payable')
			AND NOT EXISTS (SELECT 1 FROM invoices v WHERE v.id = reminders.ref_id AND v.deleted_at IS NULL AND v.amount > v.payed_amount)`,
		`UPDATE reminders SET status = 'done' WHERE status IN ('open','snoozed') AND type = 'birthday' AND due_date < CURRENT_DATE`,
		`UPDATE reminders SET status = 'done' WHERE status IN ('open','snoozed') AND type IN ('cheque_receivable','cheque_payable')
			AND NOT EXISTS (SELECT 1 FROM cheques c WHERE c.id = reminders.ref_id AND c.deleted_at IS NULL AND c.cheque_status IN (1, 2))`,
		`UPDATE reminders SET status = 'done' WHERE status IN ('open','snoozed') AND type = 'installment'
			AND NOT EXISTS (SELECT 1 FROM installment_items i WHERE i.id = reminders.ref_id AND i.deleted_at IS NULL AND i.status <> 'paid')`,
		`UPDATE reminders SET status = 'done' WHERE status IN ('open','snoozed') AND type = 'note'
			AND NOT EXISTS (SELECT 1 FROM notes n WHERE n.id = reminders.ref_id AND n.deleted_at IS NULL AND n.done = false)`,
	}
	for _, q := range closers {
		if err := tx.Exec(q).Error; err != nil {
			schemaHelper.Rollback(tx)
			return 0, err
		}
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return 0, err
	}
	return created, nil
}

// List returns the reminders the user can see now, ordered by due date. It generates first.
func (s *ReminderService) List(tenantID int64, bookID uint64, username string, now time.Time, w ReminderWindow) ([]models.Reminder, error) {
	if _, err := s.Generate(tenantID, bookID, now, w); err != nil {
		return nil, err
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var all []models.Reminder
	if err := tx.Where("book_id = ? AND status <> ?", bookID, models.ReminderDone).Order("due_date asc, id asc").Limit(1000).Find(&all).Error; err != nil {
		return nil, err
	}
	out := make([]models.Reminder, 0, len(all))
	for _, r := range all {
		if !ReminderVisible(r, username, now) {
			continue
		}
		if r.DueDate != nil {
			r.ComputedStatus = ReminderDisplayStatus(*r.DueDate, now)
		}
		out = append(out, r)
	}
	return out, nil
}

// update changes one reminder the caller may see.
func (s *ReminderService) update(tenantID int64, bookID uint64, username string, id uint64, fields map[string]interface{}) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var r models.Reminder
	if err := tx.Where("book_id = ?", bookID).First(&r, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if r.Username != "" && r.Username != username {
		schemaHelper.Rollback(tx)
		return gorm.ErrRecordNotFound // someone else's personal reminder does not exist for the caller
	}
	if err := tx.Model(&r).Updates(fields).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *ReminderService) MarkDone(tenantID int64, bookID uint64, username string, id uint64) error {
	return s.update(tenantID, bookID, username, id, map[string]interface{}{"status": models.ReminderDone})
}

// Snooze hides the reminder until the given time (which must be in the future).
func (s *ReminderService) Snooze(tenantID int64, bookID uint64, username string, id uint64, until, now time.Time) error {
	if !until.After(now) {
		return ErrInvalidReminder
	}
	return s.update(tenantID, bookID, username, id, map[string]interface{}{"status": models.ReminderSnoozed, "snooze_until": until})
}
