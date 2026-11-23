package models

type ChequeBook struct {
	Model
	BankExtraAccountID uint64 `json:"bank_extra_account_id" gorm:"not null;index"`
	Series             string `json:"series" gorm:"type:varchar(50);not null"`
	StartNumber        int64  `json:"start_number" gorm:"not null"`
	EndNumber          int64  `json:"end_number" gorm:"not null"`
	LeavesCount        int    `json:"leaves_count" gorm:"not null"`
	Status             string `json:"status" gorm:"type:varchar(20);not null;default:active"`
}

type ChequeLeaf struct {
	Model
	ChequeBookID uint64  `json:"cheque_book_id" gorm:"not null;uniqueIndex:ux_cheque_leaf_number"`
	Number       int64   `json:"number" gorm:"not null;uniqueIndex:ux_cheque_leaf_number"`
	Status       string  `json:"status" gorm:"type:varchar(20);not null;default:unused"`
	ChequeID     *uint64 `json:"cheque_id,omitempty" gorm:"index"`
	Cheque       *Cheque `json:"cheque,omitempty" gorm:"foreignKey:ChequeID"`
}
