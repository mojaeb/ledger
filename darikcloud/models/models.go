package models

import "time"

type PlanType int

const (
	PlanTypeNormal   PlanType = 1
	PlanTypeFeatured PlanType = 2
)

type BusinessStatus int

const (
	BusinessStatusPending BusinessStatus = 1
	BusinessStatusActive  BusinessStatus = 2
	BusinessStatusSuspend BusinessStatus = 3
)

type PaymentStatus int

const (
	PaymentStatusPending PaymentStatus = 1
	PaymentStatusFailed  PaymentStatus = 2
	PaymentStatusSucceed PaymentStatus = 3
)

type Plan struct {
	ID             int      `gorm:"primaryKey" json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Price          int      `json:"price"`
	MonthCredit    int      `json:"monthCredit"`
	PLanType       PlanType `json:"planType"`
	MaxUserAllowed int      `json:"maxUserAllowed"`
}

func (Plan) TableName() string { return "Plans" }

type BusinessType struct {
	ID          int    `gorm:"primaryKey" json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (BusinessType) TableName() string { return "BusinessTypes" }

type Business struct {
	ID                int            `gorm:"primaryKey" json:"id"`
	Name              string         `json:"name"`
	ServerPath        string         `json:"serverPath"`
	Description       string         `json:"description"`
	StartDate         *time.Time     `json:"startDate"`
	ExpireDate        *time.Time     `json:"expireDate"`
	PlanID            int            `json:"planId"`
	Plan              *Plan          `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
	Status            BusinessStatus `json:"status"`
	DockerComposeData string         `json:"dockerComposeData"`
	BusinessTypeID    int            `json:"businessTypeId"`
	BusinessType      *BusinessType  `gorm:"foreignKey:BusinessTypeID" json:"businessType,omitempty"`
	Contacts          []Contact      `gorm:"foreignKey:BusinessID" json:"contacts,omitempty"`
	Members           []BusinessUser `gorm:"foreignKey:BusinessID" json:"members,omitempty"`
	Identifiers       []BusinessIdentifier `gorm:"foreignKey:BusinessID" json:"identifiers,omitempty"`
	Payments          []Payment      `gorm:"foreignKey:BusinessID" json:"payments,omitempty"`
}

func (Business) TableName() string { return "Businesses" }

type BusinessUser struct {
	ID         int    `gorm:"primaryKey" json:"id"`
	Sub        string `json:"sub"`
	GivenName  string `json:"givenName"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	Role       string `json:"role"`
	IsOwner    bool   `gorm:"column:isOwner" json:"isOwner"`
	BusinessID int    `json:"businessId"`
	Business   *Business `gorm:"foreignKey:BusinessID" json:"business,omitempty"`
}

func (BusinessUser) TableName() string { return "BusinessUsers" }

type BusinessIdentifier struct {
	ID         int    `gorm:"primaryKey" json:"id"`
	Key        string `json:"key"`
	MapValue   string `json:"mapValue"`
	BusinessID int    `json:"businessId"`
}

func (BusinessIdentifier) TableName() string { return "BusinessIdentifiers" }

type Contact struct {
	ID         int    `gorm:"primaryKey" json:"id"`
	Name       string `json:"name"`
	Address    string `json:"address"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
	Mobile     string `json:"mobile"`
	Fax        string `json:"fax"`
	Instagram  string `json:"instagram"`
	Twitter    string `json:"twitter"`
	Facebook   string `json:"facebook"`
	LinkedIn   string `json:"linkedIn"`
	BusinessID *int   `json:"businessId"`
}

func (Contact) TableName() string { return "Contact" }

type Payment struct {
	ID                  int           `gorm:"primaryKey" json:"id"`
	Amount              int           `json:"amount"`
	PlanName            string        `json:"planName"`
	BusinessID          int           `json:"businessId"`
	TraceNumber         string        `json:"traceNumber"`
	ReferenceNumber     string        `json:"referenceNumber"`
	IPG                 string        `json:"ipg"`
	TransactionDateTime time.Time     `json:"transactionDateTime"`
	Status              PaymentStatus `json:"status"`
	ResponseCode        string        `json:"responseCode"`
	Memo                string        `json:"memo"`
	UserSub             string        `json:"userSub"`
	UserName            string        `json:"userName"`
}

func (Payment) TableName() string { return "Payment" }

type BusinessByUserDTO struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ServerURL   string `json:"serverUrl"`
}

type BusinessByUserCollection struct {
	Total      int64               `json:"total"`
	Collection []BusinessByUserDTO `json:"collection"`
}

type IdentityUserDTO struct {
	UserName string `json:"userName"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}

type IdentityUserSearchResult struct {
	Total      int               `json:"total"`
	Collection []IdentityUserDTO `json:"collection"`
}
