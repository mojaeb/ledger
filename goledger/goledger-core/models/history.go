package models

type History struct {
	Model
	Member      *Member  `json:"member,omitempty" gorm:"foreignkey:MemberID"`
	MemberID    uint     `json:"member_id,omitempty"`
	Type        string   `json:"type,omitempty" database:"VARCHAR(255)"`
	Description string   `json:"description,omitempty"`
	Journal     *Journal `json:"journal,omitempty" gorm:"foreignkey:JournalID"`
	JournalID   uint     `json:"journal_id,omitempty"`
}
