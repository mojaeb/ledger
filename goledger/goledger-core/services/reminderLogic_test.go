package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"goledger/goledger-core/models"
)

func TestReminderWindow(t *testing.T) {
	now := time.Date(2026, 11, 25, 15, 0, 0, 0, time.UTC)
	w := DefaultReminderWindow()
	assert.True(t, w.InWindow(time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC), now), "today")
	assert.True(t, w.InWindow(time.Date(2026, 12, 2, 23, 0, 0, 0, time.UTC), now), "7 days ahead is included")
	assert.False(t, w.InWindow(time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC), now), "8 days ahead is too far")
	assert.True(t, w.InWindow(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), now), "overdue")
	assert.False(t, w.InWindow(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), now), "overdue for more than 90 days")
	from, to := w.Bounds(now)
	assert.Equal(t, time.Date(2026, 8, 27, 0, 0, 0, 0, time.UTC), from)
	assert.Equal(t, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), to)
}

func TestReminderDisplayStatus(t *testing.T) {
	now := time.Date(2026, 11, 25, 15, 0, 0, 0, time.UTC)
	assert.Equal(t, "overdue", ReminderDisplayStatus(time.Date(2026, 11, 24, 23, 59, 0, 0, time.UTC), now))
	assert.Equal(t, "today", ReminderDisplayStatus(time.Date(2026, 11, 25, 1, 0, 0, 0, time.UTC), now))
	assert.Equal(t, "upcoming", ReminderDisplayStatus(time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), now))
}

func TestBuildReminderKey(t *testing.T) {
	due := time.Date(2026, 12, 1, 14, 30, 0, 0, time.UTC)
	k := BuildReminderKey(models.ReminderChequeReceivable, "cheques", 42, due)
	assert.Equal(t, "cheque_receivable:cheques:42:2026-12-01", k)
	assert.Equal(t, k, BuildReminderKey(models.ReminderChequeReceivable, "cheques", 42, due.Add(5*time.Hour)), "time of day does not change the key")
	assert.NotEqual(t, k, BuildReminderKey(models.ReminderChequeReceivable, "cheques", 42, due.AddDate(0, 0, 1)), "a new due date is a new reminder")
	assert.NotEqual(t, k, BuildReminderKey(models.ReminderChequePayable, "cheques", 42, due))
}

func TestReminderVisible(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	shared := models.Reminder{Status: models.ReminderOpen}
	assert.True(t, ReminderVisible(shared, "ali", now))
	assert.True(t, ReminderVisible(shared, "reza", now))
	personal := models.Reminder{Status: models.ReminderOpen, Username: "ali"}
	assert.True(t, ReminderVisible(personal, "ali", now))
	assert.False(t, ReminderVisible(personal, "reza", now), "personal reminders stay private")
	assert.False(t, ReminderVisible(models.Reminder{Status: models.ReminderDone}, "ali", now))
	assert.False(t, ReminderVisible(models.Reminder{Status: models.ReminderSnoozed, SnoozeUntil: &future}, "ali", now))
	assert.True(t, ReminderVisible(models.Reminder{Status: models.ReminderSnoozed, SnoozeUntil: &past}, "ali", now))
	assert.False(t, ReminderVisible(models.Reminder{Status: models.ReminderSnoozed}, "ali", now), "snoozed without a time stays hidden")
}

func TestBackupNames(t *testing.T) {
	name := BackupFileName(7, time.Date(2026, 11, 25, 3, 4, 5, 0, time.UTC))
	assert.Equal(t, "tenant_7_20261125_030405.dump", name)
	assert.True(t, ValidBackupName(name))
	assert.True(t, BackupBelongsToTenant(name, 7))
	assert.False(t, BackupBelongsToTenant(name, 77), "another tenant must not touch it")
	assert.False(t, BackupBelongsToTenant(name, 0))
	for _, bad := range []string{"", "../tenant_7_20261125_030405.dump", "tenant_7_20261125_030405.dump/../../etc/passwd",
		"tenant_7_20261125_030405.sql", "tenant_x_20261125_030405.dump", "/etc/passwd", "tenant_7_20261125_030405.dump\n", "tenant_7_2026_030405.dump"} {
		assert.False(t, ValidBackupName(bad), "%q", bad)
	}
}

func TestSelectBackupsToDelete(t *testing.T) {
	now := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	files := []BackupInfo{
		{"d", now.AddDate(0, 0, -40)},
		{"a", now.AddDate(0, 0, -1)},
		{"c", now.AddDate(0, 0, -20)},
		{"b", now.AddDate(0, 0, -5)},
		{"e", now.AddDate(0, 0, -90)},
	}
	assert.ElementsMatch(t, []string{"c", "d", "e"}, SelectBackupsToDelete(files, 2, 0, now), "keep the newest two")
	assert.ElementsMatch(t, []string{"d", "e"}, SelectBackupsToDelete(files, 0, 30, now), "keep the last 30 days")
	assert.ElementsMatch(t, []string{"e"}, SelectBackupsToDelete(files, 4, 30, now), "union of both rules")
	assert.Empty(t, SelectBackupsToDelete(files, 0, 0, now), "no limits means delete nothing")
	assert.Empty(t, SelectBackupsToDelete(nil, 3, 3, now))
	assert.Len(t, files, 5)
	assert.Equal(t, "d", files[0].Name, "input order is not modified")
}

func TestNextBirthday(t *testing.T) {
	now := time.Date(2026, 11, 25, 15, 0, 0, 0, time.UTC)
	assert.Equal(t, time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC), NextBirthday(time.Date(1990, 11, 25, 0, 0, 0, 0, time.UTC), now), "today counts")
	assert.Equal(t, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), NextBirthday(time.Date(1985, 12, 1, 0, 0, 0, 0, time.UTC), now))
	assert.Equal(t, time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC), NextBirthday(time.Date(2000, 3, 3, 0, 0, 0, 0, time.UTC), now), "already passed this year")
	// 29 February: celebrated on the 28th in non-leap years, on the 29th in leap years
	leapBirth := time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, time.Date(2027, 2, 28, 0, 0, 0, 0, time.UTC), NextBirthday(leapBirth, now))
	assert.Equal(t, time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC), NextBirthday(leapBirth, time.Date(2028, 1, 10, 0, 0, 0, 0, time.UTC)))
}

func TestEscapeLike(t *testing.T) {
	assert.Equal(t, `50\%`, EscapeLike("50%"))
	assert.Equal(t, `a\_b`, EscapeLike("a_b"))
	assert.Equal(t, `c:\\temp`, EscapeLike(`c:\temp`))
	assert.Equal(t, "ali", EscapeLike("ali"))
}

func TestNextBackupDelay(t *testing.T) {
	loc := time.UTC
	assert.Equal(t, 3*time.Hour, NextBackupDelay(time.Date(2026, 11, 25, 23, 0, 0, 0, loc), 2), "tomorrow 02:00")
	assert.Equal(t, 2*time.Hour, NextBackupDelay(time.Date(2026, 11, 25, 0, 0, 0, 0, loc), 2), "today 02:00")
	assert.Equal(t, 24*time.Hour, NextBackupDelay(time.Date(2026, 11, 25, 2, 0, 0, 0, loc), 2), "exactly at the hour waits for the next day")
	assert.Equal(t, 3*time.Hour, NextBackupDelay(time.Date(2026, 11, 25, 23, 0, 0, 0, loc), 99), "invalid hour falls back to 02:00")
}
