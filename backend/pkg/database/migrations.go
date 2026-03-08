package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
	"github.com/ory/dockertest/v3"
)

type Migration struct {
	Version int
	Name    string
	SQL     string
}

var migrations = []Migration{
	{
		Version: 1,
		Name:    "create_users_table",
		SQL: `
CREATE TABLE IF NOT EXISTS users (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	username VARCHAR(50) UNIQUE NOT NULL,
	email VARCHAR(255) UNIQUE NOT NULL,
	password_hash VARCHAR(255) NOT NULL,
	avatar_url VARCHAR(500),
	preferences JSONB DEFAULT '{}',
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_username ON users(username);
`,
	},
	{
		Version: 2,
		Name:    "create_ledgers_table",
		SQL: `
CREATE TABLE IF NOT EXISTS ledgers (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name VARCHAR(100) NOT NULL,
	type VARCHAR(20) NOT NULL DEFAULT 'shared',
	settings JSONB DEFAULT '{}',
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_ledgers_owner ON ledgers(owner_id);
`,
	},
	{
		Version: 3,
		Name:    "create_ledger_members_table",
		SQL: `
CREATE TABLE IF NOT EXISTS ledger_members (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	ledger_id UUID NOT NULL REFERENCES ledgers(id) ON DELETE CASCADE,
	user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	role VARCHAR(20) NOT NULL DEFAULT 'member',
	joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(ledger_id, user_id)
);
CREATE INDEX idx_ledger_members_ledger ON ledger_members(ledger_id);
CREATE INDEX idx_ledger_members_user ON ledger_members(user_id);
`,
	},
	{
		Version: 4,
		Name:    "create_categories_table",
		SQL: `
CREATE TABLE IF NOT EXISTS categories (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	ledger_id UUID REFERENCES ledgers(id) ON DELETE CASCADE,
	name VARCHAR(50) NOT NULL,
	icon VARCHAR(50),
	parent_id UUID REFERENCES categories(id) ON DELETE CASCADE,
	type VARCHAR(20) NOT NULL,
	sort_order INTEGER DEFAULT 0,
	is_default BOOLEAN DEFAULT false,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_categories_ledger ON categories(ledger_id);
CREATE INDEX idx_categories_parent ON categories(parent_id);
`,
	},
	{
		Version: 5,
		Name:    "create_accounts_table",
		SQL: `
CREATE TABLE IF NOT EXISTS accounts (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	ledger_id UUID NOT NULL REFERENCES ledgers(id) ON DELETE CASCADE,
	name VARCHAR(100) NOT NULL,
	type VARCHAR(20) NOT NULL,
	balance DECIMAL(15,2) DEFAULT 0,
	currency VARCHAR(3) DEFAULT 'USD',
	is_active BOOLEAN DEFAULT true,
	sync_config JSONB DEFAULT '{}',
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_accounts_ledger ON accounts(ledger_id);
`,
	},
	{
		Version: 6,
		Name:    "create_transactions_table",
		SQL: `
CREATE TABLE IF NOT EXISTS transactions (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	ledger_id UUID NOT NULL REFERENCES ledgers(id) ON DELETE CASCADE,
	user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	account_id UUID REFERENCES accounts(id) ON DELETE SET NULL,
	category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
	type VARCHAR(20) NOT NULL,
	amount DECIMAL(15,2) NOT NULL,
	description TEXT,
	occurred_at TIMESTAMP NOT NULL,
	recurring_transaction_id UUID,
	metadata JSONB DEFAULT '{}',
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_transactions_ledger ON transactions(ledger_id);
CREATE INDEX idx_transactions_user ON transactions(user_id);
CREATE INDEX idx_transactions_category ON transactions(category_id);
CREATE INDEX idx_transactions_account ON transactions(account_id);
CREATE INDEX idx_transactions_occurred_at ON transactions(occurred_at);
CREATE INDEX idx_transactions_type ON transactions(type);
`,
	},
	{
		Version: 7,
		Name:    "create_budgets_table",
		SQL: `
CREATE TABLE IF NOT EXISTS budgets (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	ledger_id UUID NOT NULL REFERENCES ledgers(id) ON DELETE CASCADE,
	category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
	name VARCHAR(100) NOT NULL,
	amount DECIMAL(15,2) NOT NULL,
	period_type VARCHAR(20) NOT NULL,
	start_date DATE NOT NULL,
	end_date DATE,
	alert_threshold DECIMAL(5,2) DEFAULT 80,
	rollover BOOLEAN DEFAULT false,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_budgets_ledger ON budgets(ledger_id);
CREATE INDEX idx_budgets_period ON budgets(start_date, end_date);
`,
	},
	{
		Version: 8,
		Name:    "create_recurring_transactions_table",
		SQL: `
CREATE TABLE IF NOT EXISTS recurring_transactions (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	ledger_id UUID NOT NULL REFERENCES ledgers(id) ON DELETE CASCADE,
	user_id UUID NOT NULL REFERENCES users(id),
	category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
	account_id UUID REFERENCES accounts(id) ON DELETE SET NULL,
	type VARCHAR(20) NOT NULL,
	amount DECIMAL(15,2) NOT NULL,
	description TEXT,
	frequency VARCHAR(20) NOT NULL,
	day_of_month INTEGER,
	day_of_week VARCHAR(10),
	start_date DATE NOT NULL,
	end_date DATE,
	is_active BOOLEAN DEFAULT true,
	last_processed_date DATE,
	next_due_date DATE,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_recurring_ledger ON recurring_transactions(ledger_id);
CREATE INDEX idx_recurring_next_due ON recurring_transactions(next_due_date);
`,
	},
	{
		Version: 9,
		Name:    "create_invite_codes_table",
		SQL: `
CREATE TABLE IF NOT EXISTS invite_codes (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	ledger_id UUID NOT NULL REFERENCES ledgers(id) ON DELETE CASCADE,
	code VARCHAR(20) UNIQUE NOT NULL,
	created_by UUID NOT NULL REFERENCES users(id),
	accepted_by UUID REFERENCES users(id) ON DELETE SET NULL,
	expires_at TIMESTAMP NOT NULL,
	accepted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_invite_codes_code ON invite_codes(code);
CREATE INDEX idx_invite_codes_ledger ON invite_codes(ledger_id);
`,
	},
}

// Migrate runs all database migrations
func Migrate(db *sqlx.DB) error {
	// Create migrations table if not exists
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get current version
	var currentVersion int
	err = db.Get(&currentVersion, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations")
	if err != nil {
		return fmt.Errorf("failed to get current migration version: %w", err)
	}

	// Run pending migrations
	for _, migration := range migrations {
		if migration.Version <= currentVersion {
			continue
		}

		log.Printf("Running migration: %s", migration.Name)

		tx, err := db.Beginx()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		// Execute migration SQL
		_, err = tx.Exec(migration.SQL)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %s failed: %w", migration.Name, err)
		}

		// Record migration
		_, err = tx.Exec(
			"INSERT INTO schema_migrations (version, name) VALUES ($1, $2)",
			migration.Version, migration.Name,
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to record migration %s: %w", migration.Name, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %s: %w", migration.Name, err)
		}

		log.Printf("Migration %s completed", migration.Name)
	}

	log.Println("All migrations completed successfully")
	return nil
}

// SetupTestDB creates a test database using Docker
func SetupTestDB() (*sqlx.DB, func(), error) {
	pool, err := dockertest.NewPool("")
	if err != nil {
		return nil, nil, fmt.Errorf("could not construct pool: %w", err)
	}

	resource, err := pool.Run("postgres", "15-alpine", []string{
		"POSTGRES_USER=test",
		"POSTGRES_PASSWORD=test",
		"POSTGRES_DB=testdb",
	})
	if err != nil {
		return nil, nil, fmt.Errorf("could not start resource: %w", err)
	}

	var db *sqlx.DB
	if err := pool.Retry(func() error {
		var err error
		db, err = sqlx.Connect("postgres", "postgres://test:test@localhost:"+resource.GetPort("5432/tcp")+"/testdb?sslmode=disable")
		if err != nil {
			return err
		}
		return db.Ping()
	}); err != nil {
		return nil, nil, fmt.Errorf("could not connect to database: %w", err)
	}

	cleanup := func() {
		if err := pool.Purge(resource); err != nil {
			log.Printf("could not purge resource: %v", err)
		}
	}

	return db, cleanup, nil
}
