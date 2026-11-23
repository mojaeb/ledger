package models

import (
	"time"
)

type Book struct {
	Model
	Name        string     `json:"name,omitempty" gorm:"type:VARCHAR(255);not null"`
	Meta        string     `json:"meta,omitempty"`
	Status      string     `json:"status,omitempty" gorm:"type:VARCHAR(100);not null;index"`
	StartDate   time.Time  `json:"start_date,omitempty" gorm:"not null;index"`
	EndDate     time.Time  `json:"end_date,omitempty" gorm:"not null;index"`
	PeriodState string     `json:"period_state,omitempty" gorm:"type:varchar(20);not null;default:running"`
	OpeningDate *time.Time `json:"opening_date,omitempty" gorm:"index"`
	//Modified  time.Time `json:"modified" gorm:"default:CURRENT_TIMESTAMP"`
	//Timestamp time.Time `json:"timestamp" gorm:"default:CURRENT_TIMESTAMP"`
	//Journals  []Journal `json:"journals" gorm:"foreignkey:BookID"`
	//AccountId uint      `json:"account_id"`
	//Accounts  []Account `json:"accounts"`
}

//
//func (b *Book) BeforeCreate(db *gorm.DB) error {
//	validate, err := govalidator.ValidateStruct(b)
//	b.StartDate = b.StartDate.UTC()
//	b.EndDate = b.EndDate.UTC()
//	if err != nil && validate == false {
//		fmt.Println(err.Error())
//		db.AddError(err)
//	}
//	return nil
//}
