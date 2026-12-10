package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/utils"
	"gorm.io/gorm"
)

var (
	ErrBackupNotFound   = errors.New("backup file not found")
	ErrBackupNotAllowed = errors.New("invalid backup file name")
	ErrBackupTool       = errors.New("pg_dump is not available on the server or failed; install the PostgreSQL client tools")
)

// BackupService creates and manages database backups of ONE tenant (its PostgreSQL schema) with pg_dump in the
// custom format. It never restores: restoring overwrites live data and must be done deliberately with
//
//	pg_restore --clean --if-exists -d <database> <file>
//
// after stopping the application.
type BackupService struct {
	DB *gorm.DB
	// Dir is the backup directory; empty means $BACKUP_DIR or ./backups.
	Dir string
}

func NewBackupService(db *gorm.DB) *BackupService {
	return &BackupService{DB: db}
}

func (s *BackupService) dir() string {
	if s.Dir != "" {
		return s.Dir
	}
	if d := utils.GetEnvProperty("BACKUP_DIR", nil); d != "" {
		return d
	}
	return "backups"
}

// pathFor joins the directory with a validated file name (see ValidBackupName).
func (s *BackupService) pathFor(tenantID int64, name string) (string, error) {
	if !BackupBelongsToTenant(name, tenantID) {
		return "", ErrBackupNotAllowed
	}
	return filepath.Join(s.dir(), name), nil
}

// Create runs pg_dump for the tenant schema. The password goes through PGPASSWORD, never the command line.
func (s *BackupService) Create(tenantID int64, kind string) (*models.BackupFile, error) {
	if tenantID <= 0 {
		return nil, ErrBackupNotAllowed
	}
	if kind != "auto" {
		kind = "manual"
	}
	if err := os.MkdirAll(s.dir(), 0o700); err != nil {
		return nil, err
	}
	name := BackupFileName(tenantID, time.Now())
	path, err := s.pathFor(tenantID, name)
	if err != nil {
		return nil, err
	}
	host, port, user := utils.GetEnvProperty("DB_HOST", nil), utils.GetEnvProperty("DB_PORT", nil), utils.GetEnvProperty("DB_USER", nil)
	dbName := utils.GetEnvProperty("DB_NAME", nil)
	if host == "" || user == "" || dbName == "" {
		return nil, fmt.Errorf("database connection settings are missing (DB_HOST, DB_USER, DB_NAME)")
	}
	if port == "" {
		port = "5432"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pg_dump", "-Fc", "--no-password",
		"-h", host, "-p", port, "-U", user, "-n", fmt.Sprintf("tenant_%d", tenantID), "-f", path, dbName)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+utils.GetEnvProperty("DB_PASSWORD", nil))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		_ = os.Remove(path) // never keep a partial dump
		var execErr *exec.Error
		if errors.As(err, &execErr) {
			return nil, ErrBackupTool
		}
		return nil, fmt.Errorf("pg_dump failed: %s", strings.TrimSpace(stderr.String()))
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	record := &models.BackupFile{Name: name, SizeBytes: info.Size(), Kind: kind}
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Create(record).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return record, nil
}

func (s *BackupService) List(tenantID int64) ([]models.BackupFile, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var files []models.BackupFile
	err := tx.Order("id desc").Limit(500).Find(&files).Error
	return files, err
}

// FilePath returns the path of a backup for downloading (the name is validated against the tenant).
func (s *BackupService) FilePath(tenantID int64, name string) (string, error) {
	path, err := s.pathFor(tenantID, name)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(path); err != nil {
		return "", ErrBackupNotFound
	}
	return path, nil
}

// Delete removes the file and its record.
func (s *BackupService) Delete(tenantID int64, name string) error {
	path, err := s.pathFor(tenantID, name)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Unscoped().Where("name = ?", name).Delete(&models.BackupFile{}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// ApplyRetention deletes the backups outside the retention policy and returns their names.
func (s *BackupService) ApplyRetention(tenantID int64, keepLast, keepDays int, now time.Time) ([]string, error) {
	files, err := s.List(tenantID)
	if err != nil {
		return nil, err
	}
	infos := make([]BackupInfo, 0, len(files))
	for _, f := range files {
		created := now
		if f.CreatedAt != nil {
			created = *f.CreatedAt
		}
		infos = append(infos, BackupInfo{Name: f.Name, Created: created})
	}
	removed := SelectBackupsToDelete(infos, keepLast, keepDays, now)
	for _, name := range removed {
		if err := s.Delete(tenantID, name); err != nil {
			return nil, err
		}
	}
	return removed, nil
}

// reindex adds a record for every backup file of the tenant found on disk that has none. A restore replaces
// the backup table with its old content, so without this the files created just before it would be orphaned.
func (s *BackupService) reindex(tenantID int64) error {
	entries, err := os.ReadDir(s.dir())
	if err != nil {
		return err
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !BackupBelongsToTenant(name, tenantID) {
			continue
		}
		var count int64
		if err := tx.Model(&models.BackupFile{}).Where("name = ?", name).Count(&count).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
		if count > 0 {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if err := tx.Create(&models.BackupFile{Name: name, SizeBytes: info.Size(), Kind: "auto"}).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	return schemaHelper.Commit(tx).Error
}

// Restore replaces the tenant's data with the content of a backup file. This is destructive, so:
//   - the caller must repeat the file name as confirmation;
//   - an automatic backup of the CURRENT state is taken first and the restore is refused if it fails;
//   - pg_restore runs with --single-transaction, so a failing restore changes nothing.
//
// It returns the name of the safety backup that can be restored to undo the operation.
func (s *BackupService) Restore(tenantID int64, name, confirm string) (string, error) {
	if confirm != name {
		return "", ErrRestoreNotConfirmed
	}
	path, err := s.FilePath(tenantID, name)
	if err != nil {
		return "", err
	}
	safety, err := s.Create(tenantID, "auto")
	if err != nil {
		return "", fmt.Errorf("the safety backup of the current data failed, nothing was restored: %w", err)
	}
	host, port, user := utils.GetEnvProperty("DB_HOST", nil), utils.GetEnvProperty("DB_PORT", nil), utils.GetEnvProperty("DB_USER", nil)
	dbName := utils.GetEnvProperty("DB_NAME", nil)
	if port == "" {
		port = "5432"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pg_restore", "--clean", "--if-exists", "--no-owner", "--no-password", "--single-transaction",
		"-h", host, "-p", port, "-U", user, "-n", fmt.Sprintf("tenant_%d", tenantID), "-d", dbName, path)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+utils.GetEnvProperty("DB_PASSWORD", nil))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		var execErr *exec.Error
		if errors.As(err, &execErr) {
			return safety.Name, ErrBackupTool
		}
		return safety.Name, fmt.Errorf("pg_restore failed (the data was not changed): %s", strings.TrimSpace(stderr.String()))
	}
	if err := s.reindex(tenantID); err != nil {
		return safety.Name, fmt.Errorf("restored, but the backup list could not be refreshed: %w", err)
	}
	return safety.Name, nil
}

var ErrRestoreNotConfirmed = errors.New("restore needs confirm to repeat the backup file name")
