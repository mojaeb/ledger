package models

type Tax struct {
	Model
	Name        string `json:"name" gorm:"type:varchar(255)"`
	Description string `json:"description"`
	Percent     uint   `json:"percent"`
	IsDefault   bool   `json:"is_default"`

	Products []*Product `json:"products" gorm:"many2many:product_taxes;"`
}
