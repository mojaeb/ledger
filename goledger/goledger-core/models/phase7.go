package models

// SavedReport stores the filters of a report under a name ("my reports"). It belongs to one user.
type SavedReport struct {
	Model
	Username  string `json:"username" gorm:"type:varchar(150);not null;index"`
	ReportKey string `json:"report_key" gorm:"type:varchar(60);not null;index"`
	Name      string `json:"name" gorm:"type:varchar(150);not null"`
	Filters   string `json:"filters" gorm:"type:text"` // JSON object with the report parameters
	BookId    uint64 `json:"book_id" gorm:"index"`
}
