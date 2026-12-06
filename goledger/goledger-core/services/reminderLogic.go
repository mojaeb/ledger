package services

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"goledger/goledger-core/models"
)

// ReminderWindow decides which due dates produce reminders: everything due within DaysBefore days from
// today, plus what became overdue at most MaxOverdueDays days ago (older items would only add noise).
type ReminderWindow struct {
	DaysBefore     int
	MaxOverdueDays int
}

// DefaultReminderWindow: look 7 days ahead and 90 days back.
func DefaultReminderWindow() ReminderWindow { return ReminderWindow{DaysBefore: 7, MaxOverdueDays: 90} }

// Bounds returns [from, to] (calendar days) of due dates that qualify.
func (w ReminderWindow) Bounds(now time.Time) (time.Time, time.Time) {
	today := dateOnly(now)
	return today.AddDate(0, 0, -w.MaxOverdueDays), today.AddDate(0, 0, w.DaysBefore)
}

// InWindow reports whether the due date qualifies.
func (w ReminderWindow) InWindow(due, now time.Time) bool {
	from, to := w.Bounds(now)
	d := dateOnly(due)
	return !d.Before(from) && !d.After(to)
}

// ReminderDisplayStatus is "overdue" (before today), "today" or "upcoming".
func ReminderDisplayStatus(due, now time.Time) string {
	d, today := dateOnly(due), dateOnly(now)
	switch {
	case d.Before(today):
		return "overdue"
	case d.Equal(today):
		return "today"
	}
	return "upcoming"
}

// BuildReminderKey identifies a reminder: the same source with the same due date has the same key.
func BuildReminderKey(kind, table string, id uint64, due time.Time) string {
	return fmt.Sprintf("%s:%s:%d:%s", kind, table, id, dateOnly(due).Format("2006-01-02"))
}

// ReminderVisible: shared reminders are visible to everyone, personal ones only to their owner; done
// reminders never; snoozed ones only after the snooze time.
func ReminderVisible(r models.Reminder, username string, now time.Time) bool {
	if r.Username != "" && r.Username != username {
		return false
	}
	switch r.Status {
	case models.ReminderDone:
		return false
	case models.ReminderSnoozed:
		return r.SnoozeUntil != nil && !r.SnoozeUntil.After(now)
	}
	return true
}

// ---- backup file policy ---------------------------------------------------------------------

var backupNamePattern = regexp.MustCompile(`^tenant_(\d+)_\d{8}_\d{6}\.dump$`)

// BackupFileName builds the file name of a backup: tenant_<id>_<yyyymmdd>_<hhmmss>.dump.
func BackupFileName(tenantID int64, now time.Time) string {
	return fmt.Sprintf("tenant_%d_%s.dump", tenantID, now.UTC().Format("20060102_150405"))
}

// ValidBackupName accepts only names produced by BackupFileName. Because it forbids every other character,
// a name can never contain a path separator or "..", so it is safe to join with the backup directory.
func ValidBackupName(name string) bool { return backupNamePattern.MatchString(name) }

// BackupBelongsToTenant checks the name is valid and was created for that tenant.
func BackupBelongsToTenant(name string, tenantID int64) bool {
	m := backupNamePattern.FindStringSubmatch(name)
	return m != nil && m[1] == fmt.Sprintf("%d", tenantID)
}

// BackupInfo is a backup file with its creation time.
type BackupInfo struct {
	Name    string
	Created time.Time
}

// SelectBackupsToDelete applies the retention policy: always keep the newest keepLast files and every file
// newer than keepDays days; delete the rest. With both limits at zero nothing is deleted (a safety net
// against wiping every backup by mistake).
func SelectBackupsToDelete(files []BackupInfo, keepLast, keepDays int, now time.Time) []string {
	if keepLast <= 0 && keepDays <= 0 {
		return nil
	}
	sorted := append([]BackupInfo(nil), files...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Created.After(sorted[j].Created) })
	cutoff := now.AddDate(0, 0, -keepDays)
	var remove []string
	for i, f := range sorted {
		if i < keepLast {
			continue
		}
		if keepDays > 0 && !f.Created.Before(cutoff) {
			continue
		}
		remove = append(remove, f.Name)
	}
	return remove
}

func jsonValid(s string) bool { return json.Valid([]byte(s)) }

// NextBirthday is the next occurrence of the birthday on or after today. A 29 February birthday is
// celebrated on 28 February in years that are not leap years.
func NextBirthday(birth, now time.Time) time.Time {
	today := dateOnly(now)
	occurrence := func(year int) time.Time {
		month, day := birth.Month(), birth.Day()
		if month == time.February && day == 29 && !isLeapYear(year) {
			day = 28
		}
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}
	next := occurrence(today.Year())
	if next.Before(today) {
		next = occurrence(today.Year() + 1)
	}
	return next
}

func isLeapYear(y int) bool { return y%4 == 0 && (y%100 != 0 || y%400 == 0) }

// EscapeLike escapes the wildcard characters of a user search so "50%" is searched literally.
func EscapeLike(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(q)
}

// NextBackupDelay is how long to wait until the next run at the given hour of the day (server time).
func NextBackupDelay(now time.Time, hour int) time.Duration {
	if hour < 0 || hour > 23 {
		hour = 2
	}
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, now.Location())
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next.Sub(now)
}
