package db

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"darikcloud/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(path string) (*gorm.DB, error) {
	gdb, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	if err := gdb.AutoMigrate(
		&models.Plan{},
		&models.BusinessType{},
		&models.Business{},
		&models.BusinessUser{},
		&models.BusinessIdentifier{},
		&models.Contact{},
		&models.Payment{},
	); err != nil {
		return nil, err
	}
	return gdb, nil
}

func SeedIfEmpty(gdb *gorm.DB) error {
	var count int64
	if err := gdb.Model(&models.Plan{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	plans := []models.Plan{
		{Name: "Free", Description: "Starter plan", Price: 0, MonthCredit: 1, PLanType: models.PlanTypeNormal, MaxUserAllowed: 2},
		{Name: "Pro", Description: "Professional plan", Price: 500000, MonthCredit: 1, PLanType: models.PlanTypeFeatured, MaxUserAllowed: 10},
	}
	if err := gdb.Create(&plans).Error; err != nil {
		return err
	}

	bt := models.BusinessType{Name: "Accounting", Description: "Default business type"}
	if err := gdb.Create(&bt).Error; err != nil {
		return err
	}
	return nil
}

// SeedDemoBusiness creates a sample business + member iman if no businesses exist.
func SeedDemoBusiness(gdb *gorm.DB, serverPath string) error {
	var count int64
	if err := gdb.Model(&models.Business{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	var plan models.Plan
	if err := gdb.First(&plan).Error; err != nil {
		return err
	}
	var bt models.BusinessType
	if err := gdb.First(&bt).Error; err != nil {
		return err
	}
	if serverPath == "" {
		serverPath = "demo"
	}
	now := time.Now().UTC()
	expire := now.AddDate(1, 0, 0)
	biz := models.Business{
		Name:           "کسب‌وکار نمونه",
		ServerPath:     serverPath,
		Description:    "Demo business linked for local development",
		StartDate:      &now,
		ExpireDate:     &expire,
		PlanID:         plan.ID,
		BusinessTypeID: bt.ID,
		Status:         models.BusinessStatusActive,
		Members: []models.BusinessUser{
			{Username: "iman", GivenName: "Iman", Email: "iman@local", Role: "Admin", IsOwner: true},
			{Username: "admin", GivenName: "Admin", Email: "admin@local", Role: "Admin", IsOwner: false},
		},
		Contacts: []models.Contact{
			{Name: "Support", Phone: "02100000000", Mobile: "09120000000"},
		},
	}
	return gdb.Create(&biz).Error
}

// ImportLegacy copies data from the C# EF SQLite database into the Go DB.
func ImportLegacy(dst *gorm.DB, legacyPath string) (string, error) {
	if _, err := os.Stat(legacyPath); err != nil {
		return "", fmt.Errorf("legacy db not found: %w", err)
	}

	src, err := gorm.Open(sqlite.Open(legacyPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return "", err
	}

	var (
		plansImported, typesImported, bizImported, usersImported int
	)

	var plans []models.Plan
	_ = src.Table("Plans").Find(&plans).Error
	for _, p := range plans {
		var exists models.Plan
		if err := dst.Where("id = ?", p.ID).First(&exists).Error; err == nil {
			continue
		}
		if err := dst.Create(&p).Error; err == nil {
			plansImported++
		}
	}

	var types []models.BusinessType
	_ = src.Table("BusinessTypes").Find(&types).Error
	for _, t := range types {
		var exists models.BusinessType
		if err := dst.Where("id = ?", t.ID).First(&exists).Error; err == nil {
			continue
		}
		if err := dst.Create(&t).Error; err == nil {
			typesImported++
		}
	}

	var businesses []models.Business
	_ = src.Table("Businesses").Find(&businesses).Error
	for _, b := range businesses {
		var exists models.Business
		if err := dst.Where("id = ?", b.ID).First(&exists).Error; err == nil {
			continue
		}
		b.Plan = nil
		b.BusinessType = nil
		b.Members = nil
		b.Contacts = nil
		b.Identifiers = nil
		b.Payments = nil
		if err := dst.Create(&b).Error; err == nil {
			bizImported++
		}
	}

	var users []models.BusinessUser
	// EF used IsOwner column as "isOwner"
	type legacyUser struct {
		ID         int
		Sub        string
		GivenName  string
		Username   string
		Email      string
		Role       string
		IsOwner    bool `gorm:"column:isOwner"`
		BusinessID int
	}
	var legacyUsers []legacyUser
	if err := src.Table("BusinessUsers").Find(&legacyUsers).Error; err != nil {
		// try default column name
		_ = src.Find(&users).Error
	} else {
		for _, u := range legacyUsers {
			users = append(users, models.BusinessUser{
				ID: u.ID, Sub: u.Sub, GivenName: u.GivenName, Username: u.Username,
				Email: u.Email, Role: u.Role, IsOwner: u.IsOwner, BusinessID: u.BusinessID,
			})
		}
	}
	for _, u := range users {
		var exists models.BusinessUser
		if err := dst.Where("id = ?", u.ID).First(&exists).Error; err == nil {
			continue
		}
		u.Business = nil
		if err := dst.Create(&u).Error; err == nil {
			usersImported++
		}
	}

	var contacts []models.Contact
	_ = src.Table("Contact").Find(&contacts).Error
	for _, c := range contacts {
		var exists models.Contact
		if err := dst.Where("id = ?", c.ID).First(&exists).Error; err == nil {
			continue
		}
		_ = dst.Create(&c)
	}

	msg := fmt.Sprintf("imported plans=%d types=%d businesses=%d users=%d from %s",
		plansImported, typesImported, bizImported, usersImported, legacyPath)
	log.Println(msg)
	return msg, nil
}

func NormalizePath(p string) string {
	return strings.TrimSpace(p)
}
