package services

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"goledger/goledger-core/models"
	"goledger/utils"
	"gorm.io/gorm"
)

// BackupScheduler takes a daily automatic backup of every company and applies the retention policy.
// It is OFF unless BACKUP_AUTO_ENABLED=true. Settings: BACKUP_AUTO_HOUR (0-23, default 2, server time),
// BACKUP_KEEP_LAST (default 7) and BACKUP_KEEP_DAYS (default 30).
type BackupScheduler struct {
	DB       *gorm.DB
	Hour     int
	KeepLast int
	KeepDays int
	stop     chan struct{}
}

func envInt(key string, def int) int {
	if v, err := strconv.Atoi(utils.GetEnvProperty(key, nil)); err == nil {
		return v
	}
	return def
}

// NewBackupSchedulerFromEnv returns nil when automatic backups are not enabled.
func NewBackupSchedulerFromEnv(db *gorm.DB) *BackupScheduler {
	if utils.GetEnvProperty("BACKUP_AUTO_ENABLED", nil) != "true" {
		return nil
	}
	return &BackupScheduler{DB: db, Hour: envInt("BACKUP_AUTO_HOUR", 2), KeepLast: envInt("BACKUP_KEEP_LAST", 7),
		KeepDays: envInt("BACKUP_KEEP_DAYS", 30), stop: make(chan struct{})}
}

// Start runs the scheduler in the background until Stop is called.
func (s *BackupScheduler) Start() {
	go func() {
		for {
			timer := time.NewTimer(NextBackupDelay(time.Now(), s.Hour))
			select {
			case <-timer.C:
				s.RunOnce()
			case <-s.stop:
				timer.Stop()
				return
			}
		}
	}()
}

func (s *BackupScheduler) Stop() { close(s.stop) }

// RunOnce backs up every company. A failure of one company is logged and never stops the others.
func (s *BackupScheduler) RunOnce() {
	var tenantIDs []int64
	if err := s.DB.Model(&models.Tenant{}).Where("deleted_at IS NULL").Pluck("tenant_id", &tenantIDs).Error; err != nil {
		utils.Log("error", fmt.Sprintf("backup scheduler: cannot list tenants: %v", err))
		return
	}
	service := NewBackupService(s.DB)
	for _, id := range tenantIDs {
		if _, err := service.Create(id, "auto"); err != nil {
			utils.Log("error", fmt.Sprintf("backup scheduler: tenant %d backup failed: %v", id, err))
			continue
		}
		if _, err := service.ApplyRetention(id, s.KeepLast, s.KeepDays, time.Now()); err != nil {
			utils.Log("error", fmt.Sprintf("backup scheduler: tenant %d retention failed: %v", id, err))
		}
	}
	_ = os.Stdout.Sync()
}
