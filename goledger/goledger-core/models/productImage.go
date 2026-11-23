package models

type ProductImage struct {
	Model
	Name       string   `json:"name" gorm:"type:varchar(255)"`
	Url        string   `json:"url"`
	BucketName string   `json:"bucket_name" gorm:"type:varchar(255)"`
	FileName   string   `json:"original_file_name" gorm:"type:varchar(255)"`
	ProductId  uint64   `json:"product_id"`
	Product    *Product `json:"product" gorm:"foreignKey:ProductId"`
}
