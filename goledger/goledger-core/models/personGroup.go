package models

// PersonGroup organizes person extra accounts into a tenant-scoped hierarchy.
type PersonGroup struct {
	Model
	ParentID *uint64       `json:"parent_id,omitempty" gorm:"index"`
	Name     string        `json:"name" gorm:"type:varchar(155);not null"`
	Code     string        `json:"code" gorm:"type:varchar(50);not null;uniqueIndex"`
	Parent   *PersonGroup  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []PersonGroup `json:"children,omitempty" gorm:"foreignKey:ParentID"`
}
