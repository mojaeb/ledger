package queries

const (
	JournalsTableQuery = `
		CREATE TABLE IF NOT EXISTS %s ("id"  bigserial,"created_at" timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
		"type" integer,
		"original_journal_id" integer DEFAULT NULL,
		"updated_at" timestamp with time zone DEFAULT CURRENT_TIMESTAMP,"deleted_at" timestamp with time zone DEFAULT null,"seq" integer DEFAULT 1,"status" text NOT NULL,
		"approved" boolean DEFAULT true,
		"datetime" timestamp with time zone,"memo" text,"voided" boolean DEFAULT false,"void_reason" text,"book_id" integer NOT NULL  , PRIMARY KEY ("id"))
		 ; 
`
	TransactionsTableQuery = `
	 CREATE TABLE  IF NOT EXISTS %s ("id"  bigserial,"created_at" timestamp with time zone 
	 DEFAULT CURRENT_TIMESTAMP,"updated_at" timestamp with time zone DEFAULT CURRENT_TIMESTAMP,"deleted_at" timestamp with time zone DEFAULT null,
	"credit" numeric,"debit" numeric,"meta" jsonb,"datetime" timestamp with time zone,"memo" text,"voided" boolean DEFAULT false,
    "void_reason" text,"approved" boolean DEFAULT true,"template_id" integer,
	"extra_account_id" integer,"book_id" integer,"journal_id" integer,
	"original_journal_id" integer,"general_account_id" integer,"default_account_id" integer , PRIMARY KEY ("id")) ;
`

	CreateJournalTablePartitionQuery = `
	CREATE TABLE IF NOT EXISTS %s PARTITION OF journals FOR VALUES IN (%d);
`

	CrateTransactionTablePartitionQuery = `
	CREATE TABLE IF NOT EXISTS %s PARTITION OF transactions FOR VALUES IN (%d);
`

	ADDCodeUniqueConstraintQuery = `
	ALTER TABLE %s ADD CONSTRAINT %s_unique_code UNIQUE(code)
`

	ADDNameUniqueConstraintQuery = `
	ALTER TABLE %s ADD CONSTRAINT %s_unique_name UNIQUE(name)
`

	ADDTenantIdMemberIdUniqQuery = `
	ALTER TABLE %s ADD CONSTRAINT %s_unique_member_and_tenant_id UNIQUE(tenant_id,member_id)
`

	AccountsTableParentForeignKeyQuery = `ALTER TABLE accounts ADD CONSTRAINT FK_parent_id FOREIGN KEY (parent_id) REFERENCES accounts(id);
`

	CreateSchemaQuery = `CREATE SCHEMA IF NOT EXISTS %s`
)
