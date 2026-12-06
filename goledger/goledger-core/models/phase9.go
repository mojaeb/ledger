package models

import "time"

// LoginLog records every login attempt (successful or not). It lives in the public schema because the
// login happens before a company is chosen. It is append-only.
type LoginLog struct {
	Model
	Username  string `json:"username" gorm:"type:varchar(150);index"`
	IP        string `json:"ip" gorm:"type:varchar(64)"`
	UserAgent string `json:"user_agent" gorm:"type:varchar(300)"`
	Success   bool   `json:"success" gorm:"index"`
	Reason    string `json:"reason,omitempty" gorm:"type:varchar(100)"`
}

// AuditLog is the trail of a change: who did what, when, from where, and (where the service records it)
// the changed fields with their old and new values. It is append-only: nothing in the application edits or
// deletes it.
type AuditLog struct {
	Model
	Username string     `json:"username" gorm:"type:varchar(150);index"`
	Action   string     `json:"action" gorm:"type:varchar(200);index"` // e.g. "PUT /v1/invoices/:id"
	Table    string     `json:"table" gorm:"column:table_name;type:varchar(80);index"`
	RowId    uint64     `json:"row_id" gorm:"index"`
	Before   string     `json:"before,omitempty" gorm:"type:text"` // JSON
	After    string     `json:"after,omitempty" gorm:"type:text"`  // JSON (request body for request-level entries)
	Changes  string     `json:"changes,omitempty" gorm:"type:text"` // JSON diff {field:{from,to}}
	Status   int        `json:"status"`                              // HTTP status of the request
	IP       string     `json:"ip" gorm:"type:varchar(64)"`
	At       *time.Time `json:"at" gorm:"index"`
	BookId   uint64     `json:"book_id" gorm:"index"`
}

// MemberLimit is one business restriction of a user (see the Limit* keys in the services package).
type MemberLimit struct {
	Model
	Username string  `json:"username" gorm:"type:varchar(150);not null;uniqueIndex:ux_member_limit"`
	Key      string  `json:"key" gorm:"type:varchar(60);not null;uniqueIndex:ux_member_limit"`
	Value    float64 `json:"value"`
}
