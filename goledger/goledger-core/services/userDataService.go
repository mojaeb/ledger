package services

import (
	"errors"
	"strings"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrInvalidUserData = errors.New("invalid request: a user, a title/key and valid content are required")

// UserDataService stores per-user data: notes, preferences and the dashboard layout. Every method
// takes the username and only ever reads or writes that user's rows.
type UserDataService struct {
	DB *gorm.DB
}

func NewUserDataService(db *gorm.DB) *UserDataService {
	return &UserDataService{DB: db}
}

// ---- notes ----------------------------------------------------------------------------------

func (s *UserDataService) ListNotes(tenantID int64, bookID uint64, username string, includeDone bool) ([]models.Note, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	query := tx.Where("username = ? AND book_id = ?", username, bookID)
	if !includeDone {
		query = query.Where("done = ?", false)
	}
	var notes []models.Note
	err := query.Order("id desc").Limit(500).Find(&notes).Error
	return notes, err
}

func (s *UserDataService) SaveNote(tenantID int64, bookID uint64, username string, n *models.Note) error {
	if username == "" || n == nil {
		return ErrInvalidUserData
	}
	n.Title = strings.TrimSpace(n.Title)
	if n.Title == "" {
		return ErrInvalidUserData
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if n.ID != 0 {
		// an update may only touch the caller's own note
		var existing models.Note
		if err := tx.Where("id = ? AND username = ? AND book_id = ?", n.ID, username, bookID).First(&existing).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	n.Username, n.BookId = username, bookID
	if err := tx.Save(n).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *UserDataService) DeleteNote(tenantID int64, bookID uint64, username string, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	res := tx.Where("id = ? AND username = ? AND book_id = ?", id, username, bookID).Delete(&models.Note{})
	if res.Error != nil {
		schemaHelper.Rollback(tx)
		return res.Error
	}
	if res.RowsAffected == 0 {
		schemaHelper.Rollback(tx)
		return gorm.ErrRecordNotFound
	}
	return schemaHelper.Commit(tx).Error
}

// ---- settings and dashboard -----------------------------------------------------------------

func (s *UserDataService) ListSettings(tenantID int64, username string) (map[string]string, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var rows []models.UserSetting
	if err := tx.Where("username = ?", username).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		out[r.Key] = r.Value
	}
	return out, nil
}

// SetSetting creates or replaces one preference (value up to 10 KB).
func (s *UserDataService) SetSetting(tenantID int64, username, key, value string) error {
	key = strings.TrimSpace(key)
	if username == "" || key == "" || len(key) > 80 || len(value) > 10*1024 {
		return ErrInvalidUserData
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	row := models.UserSetting{Username: username, Key: key, Value: value}
	err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "username"}, {Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&row).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *UserDataService) GetDashboard(tenantID int64, username string) (string, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var rows []models.UserDashboard
	if err := tx.Where("username = ?", username).Limit(1).Find(&rows).Error; err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "", nil
	}
	return rows[0].Layout, nil
}

// SetDashboard stores the layout (must be valid JSON, up to 100 KB).
func (s *UserDataService) SetDashboard(tenantID int64, username, layout string) error {
	if username == "" || len(layout) > 100*1024 || !jsonValid(layout) {
		return ErrInvalidUserData
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	row := models.UserDashboard{Username: username, Layout: layout}
	err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "username"}},
		DoUpdates: clause.AssignmentColumns([]string{"layout", "updated_at"}),
	}).Create(&row).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// PhoneBookEntry is one phone number of a person.
type PhoneBookEntry struct {
	PersonId uint64 `json:"person_id"`
	Name     string `json:"name"`
	Code     int    `json:"code"`
	Title    string `json:"title"`
	Phone    string `json:"phone"`
}

// PhoneBook lists the phone numbers stored on the addresses of persons, optionally filtered by a name,
// code or phone fragment (wildcards in the search text are escaped, so it is matched literally).
func (s *UserDataService) PhoneBook(tenantID int64, search string, page, perPage int) ([]PhoneBookEntry, error) {
	limit, offset, _, _ := NormalizePaging(page, perPage)
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	query := `SELECT e.id AS person_id, e.name AS name, e.code AS code, COALESCE(a.title,'') AS title, a.phone_number AS phone
		FROM extra_accounts e JOIN person_addresses a ON a.extra_account_id = e.id AND a.deleted_at IS NULL
		WHERE e.deleted_at IS NULL AND a.phone_number <> ''`
	args := []interface{}{}
	if search = strings.TrimSpace(search); search != "" {
		like := "%" + EscapeLike(search) + "%"
		query += ` AND (e.name ILIKE ? OR a.phone_number LIKE ? OR CAST(e.code AS text) LIKE ?)`
		args = append(args, like, like, like)
	}
	query += ` ORDER BY e.name ASC, e.id ASC, a.id ASC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	var rows []PhoneBookEntry
	err := tx.Raw(query, args...).Scan(&rows).Error
	return rows, err
}
