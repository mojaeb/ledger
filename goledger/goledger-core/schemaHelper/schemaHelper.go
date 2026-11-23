package schemaHelper

import (
	"context"
	"fmt"
	"goledger/goledger-core/database"
	"gorm.io/gorm"
)

type TransactionContext struct {
	IsTransaction bool
	IgnoreCommit  bool
}

func Start(db *gorm.DB, tenantId int64) *gorm.DB {

	meta := &TransactionContext{}
	ct := db.Statement.Context
	if ct != nil {
		v := ct.Value("meta")
		if v != nil {
			meta = v.(*TransactionContext)
		}
	}
	if meta.IsTransaction {
		c := context.Background()
		meta.IgnoreCommit = true
		ctx := context.WithValue(c, "meta", meta)
		db.Statement.Context = ctx
		return db
	} else {
		c := context.Background()
		ctx := context.WithValue(c, "meta", &TransactionContext{IsTransaction: true, IgnoreCommit: false})
		tx := db.Begin().WithContext(ctx)
		//tx := db.Begin()
		//tx.Statement.Schema = &schema.Schema{Name:  fmt.Sprintf("SET search_path to tenant_%d", tenantId)}

		tx.Exec(fmt.Sprintf("SET search_path to 'tenant_%d'", tenantId))
		//	tx.Statement.TableExpr = nil

		return tx
	}
}

func Commit(db *gorm.DB) *gorm.DB {
	meta := &TransactionContext{}

	ct := db.Statement.Context
	if ct != nil {
		v := ct.Value("meta")
		if v != nil {
			meta = v.(*TransactionContext)
		}
	}

	if meta.IgnoreCommit == true {
		meta.IgnoreCommit = false
		c := context.Background()
		ctx := context.WithValue(c, "meta", meta)
		db.Statement.Context = ctx
		return db
	} else {
		db.Exec("SET search_path to 'public'")
		db.Commit()
		meta.IsTransaction = false
		meta.IgnoreCommit = false
		c := context.Background()
		ctx := context.WithValue(c, "meta", meta)
		db.Statement.Context = ctx
		return db
	}

}

func Rollback(db *gorm.DB) *gorm.DB {
	meta := &TransactionContext{}

	ct := db.Statement.Context
	if ct != nil {
		v := ct.Value("meta")
		if v != nil {
			meta = v.(*TransactionContext)
		}
	}

	if meta.IgnoreCommit == true {
		meta.IsTransaction = false
		meta.IgnoreCommit = false
		c := context.Background()
		ctx := context.WithValue(c, "meta", meta)
		db.Statement.Context = ctx
		return db
	}
	//db= db.Exec("SET search_path to 'public'")
	db.Rollback()
	meta.IsTransaction = false
	meta.IgnoreCommit = false
	c := context.Background()
	ctx := context.WithValue(c, "meta", meta)
	database.DB.Exec("SET search_path to 'public'")
	database.DB.Statement.Context = ctx
	db.Statement.Context = ctx
	return db
}
