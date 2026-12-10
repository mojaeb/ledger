package services

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

var ErrInvalidLimit = errors.New("invalid limit: the key must be one of the supported limits and the value must not be negative")

// AuditService writes and reads the audit trail. It deliberately has no method that edits or deletes an
// entry: the trail is append-only from the application's point of view.
type AuditService struct {
	DB *gorm.DB
}

func NewAuditService(db *gorm.DB) *AuditService {
	return &AuditService{DB: db}
}

// Record stores one entry (At defaults to now). Callers treat a failure as non-fatal and only log it.
func (s *AuditService) Record(tenantID int64, entry *models.AuditLog) error {
	if entry.At == nil {
		now := time.Now()
		entry.At = &now
	}
	entry.ID = 0
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Create(entry).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// RecordChange stores a before/after entry of a row: the redacted snapshots and the list of changed fields.
// An entry is written even when nothing changed, because the attempt itself is part of the trail.
func (s *AuditService) RecordChange(tenantID int64, bookID uint64, username, action, table string, rowID uint64, before, after interface{}, ip string) error {
	beforeMap, err := StructToMap(before)
	if err != nil {
		return err
	}
	afterMap, err := StructToMap(after)
	if err != nil {
		return err
	}
	changes, _ := json.Marshal(AuditDiff(beforeMap, afterMap))
	b, _ := json.Marshal(RedactSensitive(beforeMap))
	a, _ := json.Marshal(RedactSensitive(afterMap))
	return s.Record(tenantID, &models.AuditLog{
		Username: username, Action: action, Table: table, RowId: rowID, BookId: bookID, IP: ip,
		Before: string(b), After: string(a), Changes: string(changes), Status: 200,
	})
}

// AuditFilter narrows the audit list.
type AuditFilter struct {
	Username string
	Table    string
	RowID    uint64
	From, To *time.Time
	Page     int
	PerPage  int
}

// List returns the entries newest first, with the total count for paging.
func (s *AuditService) List(tenantID int64, bookID uint64, f AuditFilter) ([]models.AuditLog, int64, error) {
	limit, offset, _, _ := NormalizePaging(f.Page, f.PerPage)
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	query := tx.Model(&models.AuditLog{}).Where("(book_id = ? OR book_id = 0)", bookID)
	if f.Username != "" {
		query = query.Where("username = ?", f.Username)
	}
	if f.Table != "" {
		query = query.Where("table_name = ?", f.Table)
	}
	if f.RowID != 0 {
		query = query.Where("row_id = ?", f.RowID)
	}
	if f.From != nil {
		query = query.Where("at >= ?", dateOnly(*f.From))
	}
	if f.To != nil {
		query = query.Where("at < ?", dateOnly(*f.To).AddDate(0, 0, 1))
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []models.AuditLog
	err := query.Order("id desc").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

// ---- login log (public schema) --------------------------------------------------------------

type LoginLogService struct {
	DB *gorm.DB
}

func NewLoginLogService(db *gorm.DB) *LoginLogService {
	return &LoginLogService{DB: db}
}

// Record stores a login attempt. It never returns an error to the caller: logging must not break logging in.
func (s *LoginLogService) Record(username, ip, userAgent string, success bool, reason string) {
	if len(userAgent) > 300 {
		userAgent = userAgent[:300]
	}
	_ = s.DB.Create(&models.LoginLog{Username: strings.ToLower(username), IP: ip, UserAgent: userAgent, Success: success, Reason: reason}).Error
}

// LoginFilter narrows the login list.
type LoginFilter struct {
	Username string
	Success  *bool
	Page     int
	PerPage  int
}

func (s *LoginLogService) List(f LoginFilter) ([]models.LoginLog, int64, error) {
	limit, offset, _, _ := NormalizePaging(f.Page, f.PerPage)
	query := s.DB.Model(&models.LoginLog{})
	if f.Username != "" {
		query = query.Where("username = ?", strings.ToLower(f.Username))
	}
	if f.Success != nil {
		query = query.Where("success = ?", *f.Success)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []models.LoginLog
	err := query.Order("id desc").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

// ---- member limits --------------------------------------------------------------------------

// ValidLimitKey reports whether the key is one of the supported limits.
func ValidLimitKey(key string) bool {
	switch key {
	case LimitMaxDiscountPercent, LimitMaxInvoiceAmount, LimitEditDays:
		return true
	}
	return false
}

type MemberLimitService struct {
	DB *gorm.DB
}

func NewMemberLimitService(db *gorm.DB) *MemberLimitService {
	return &MemberLimitService{DB: db}
}

// Get returns the user's limits as key -> value (empty when none is set).
func (s *MemberLimitService) Get(tenantID int64, username string) (map[string]float64, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var rows []models.MemberLimit
	if err := tx.Where("username = ?", strings.ToLower(username)).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]float64, len(rows))
	for _, r := range rows {
		out[r.Key] = r.Value
	}
	return out, nil
}

// Set creates or replaces one limit of a user. A value of 0 means "no limit".
func (s *MemberLimitService) Set(tenantID int64, username, key string, value float64) error {
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" || !ValidLimitKey(key) || value < 0 {
		return ErrInvalidLimit
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var existing []models.MemberLimit
	if err := tx.Where("username = ? AND key = ?", username, key).Limit(1).Find(&existing).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	row := models.MemberLimit{Username: username, Key: key, Value: value}
	if len(existing) == 1 {
		row.ID = existing[0].ID
	}
	if err := tx.Save(&row).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// Delete removes one limit (the user becomes unlimited for that key).
func (s *MemberLimitService) Delete(tenantID int64, username, key string) error {
	if !ValidLimitKey(key) {
		return ErrInvalidLimit
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Unscoped().Where("username = ? AND key = ?", strings.ToLower(username), key).Delete(&models.MemberLimit{}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}
