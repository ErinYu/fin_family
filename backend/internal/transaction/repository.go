package transaction

import (
	"context"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/finfamily/backend/pkg/database"
)

var (
	ErrTransactionNotFound = errors.New("transaction not found")
)

type Repository interface {
	Create(ctx context.Context, txn *Transaction) error
	FindByID(ctx context.Context, id string) (*Transaction, error)
	Find(ctx context.Context, filter TransactionFilter) ([]*Transaction, error)
	Update(ctx context.Context, txn *Transaction) error
	Delete(ctx context.Context, id string) error

	CreateRecurring(ctx context.Context, rt *RecurringTransaction) error
	FindRecurringByLedger(ctx context.Context, ledgerID string) ([]*RecurringTransaction, error)
	UpdateRecurring(ctx context.Context, rt *RecurringTransaction) error
	DeleteRecurring(ctx context.Context, id string) error
}

type PostgresRepository struct {
	db *sqlx.DB
}

func NewPostgresRepository(db *sqlx.DB) Repository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, txn *Transaction) error {
	txn.ID = database.GetUUID()
	txn.CreatedAt = time.Now()
	txn.UpdatedAt = time.Now()

	query := `
		INSERT INTO transactions
		(id, ledger_id, user_id, account_id, category_id, type, amount, description, occurred_at, recurring_transaction_id, metadata, created_at, updated_at)
		VALUES
		(:id, :ledger_id, :user_id, :account_id, :category_id, :type, :amount, :description, :occurred_at, :recurring_transaction_id, :metadata, :created_at, :updated_at)
		RETURNING *
	`

	rows, err := r.db.NamedQueryContext(ctx, query, txn)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		return rows.StructScan(txn)
	}

	return errors.New("failed to create transaction")
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (*Transaction, error) {
	var txn Transaction
	query := `
		SELECT t.*,
			c.name as category_name,
			a.name as account_name
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id
		LEFT JOIN accounts a ON t.account_id = a.id
		WHERE t.id = $1
	`
	err := r.db.GetContext(ctx, &txn, query, id)
	if err != nil {
		return nil, ErrTransactionNotFound
	}
	return &txn, nil
}

func (r *PostgresRepository) Find(ctx context.Context, filter TransactionFilter) ([]*Transaction, error) {
	var transactions []*Transaction

	query := `
		SELECT t.*,
			c.name as category_name,
			a.name as account_name
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id
		LEFT JOIN accounts a ON t.account_id = a.id
		WHERE 1=1
	`
	args := make([]interface{}, 0)
	argCount := 1

	if filter.LedgerID != nil {
		query += ` AND t.ledger_id = $` + string(rune('0'+argCount))
		args = append(args, *filter.LedgerID)
		argCount++
	}

	if filter.UserID != nil {
		query += ` AND t.user_id = $` + string(rune('0'+argCount))
		args = append(args, *filter.UserID)
		argCount++
	}

	if filter.Type != nil {
		query += ` AND t.type = $` + string(rune('0'+argCount))
		args = append(args, *filter.Type)
		argCount++
	}

	if filter.CategoryID != nil {
		query += ` AND t.category_id = $` + string(rune('0'+argCount))
		args = append(args, *filter.CategoryID)
		argCount++
	}

	if filter.AccountID != nil {
		query += ` AND t.account_id = $` + string(rune('0'+argCount))
		args = append(args, *filter.AccountID)
		argCount++
	}

	if filter.StartDate != nil {
		query += ` AND t.occurred_at >= $` + string(rune('0'+argCount))
		args = append(args, *filter.StartDate)
		argCount++
	}

	if filter.EndDate != nil {
		query += ` AND t.occurred_at <= $` + string(rune('0'+argCount))
		args = append(args, *filter.EndDate)
		argCount++
	}

	if filter.Search != nil {
		query += ` AND (t.description ILIKE $` + string(rune('0'+argCount)) + `)`
		args = append(args, "%"+*filter.Search+"%")
		argCount++
	}

	query += ` ORDER BY t.occurred_at DESC`

	if filter.Limit > 0 {
		query += ` LIMIT $` + string(rune('0'+argCount))
		args = append(args, filter.Limit)
		argCount++
	}

	if filter.Offset > 0 {
		query += ` OFFSET $` + string(rune('0'+argCount))
		args = append(args, filter.Offset)
	}

	err := r.db.SelectContext(ctx, &transactions, query, args...)
	return transactions, err
}

func (r *PostgresRepository) Update(ctx context.Context, txn *Transaction) error {
	txn.UpdatedAt = time.Now()

	query := `
		UPDATE transactions
		SET
			account_id = COALESCE(:account_id, account_id),
			category_id = COALESCE(:category_id, category_id),
			amount = COALESCE(:amount, amount),
			description = COALESCE(:description, description),
			occurred_at = COALESCE(:occurred_at, occurred_at),
			metadata = COALESCE(:metadata, metadata),
			updated_at = :updated_at
		WHERE id = :id
	`

	result, err := r.db.NamedExecContext(ctx, query, txn)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrTransactionNotFound
	}

	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM transactions WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrTransactionNotFound
	}

	return nil
}

func (r *PostgresRepository) CreateRecurring(ctx context.Context, rt *RecurringTransaction) error {
	rt.ID = database.GetUUID()
	rt.CreatedAt = time.Now()
	rt.UpdatedAt = time.Now()

	query := `
		INSERT INTO recurring_transactions
		(id, ledger_id, user_id, category_id, account_id, type, amount, description, frequency, day_of_month, day_of_week, start_date, end_date, is_active, last_processed_date, next_due_date, created_at, updated_at)
		VALUES
		(:id, :ledger_id, :user_id, :category_id, :account_id, :type, :amount, :description, :frequency, :day_of_month, :day_of_week, :start_date, :end_date, :is_active, :last_processed_date, :next_due_date, :created_at, :updated_at)
		RETURNING *
	`

	rows, err := r.db.NamedQueryContext(ctx, query, rt)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		return rows.StructScan(rt)
	}

	return errors.New("failed to create recurring transaction")
}

func (r *PostgresRepository) FindRecurringByLedger(ctx context.Context, ledgerID string) ([]*RecurringTransaction, error) {
	var rec []*RecurringTransaction
	query := `SELECT * FROM recurring_transactions WHERE ledger_id = $1 AND is_active = true ORDER BY next_due_date ASC`
	err := r.db.SelectContext(ctx, &rec, query, ledgerID)
	return rec, err
}

func (r *PostgresRepository) UpdateRecurring(ctx context.Context, rt *RecurringTransaction) error {
	rt.UpdatedAt = time.Now()

	query := `
		UPDATE recurring_transactions
		SET
			category_id = COALESCE(:category_id, category_id),
			account_id = COALESCE(:account_id, account_id),
			amount = COALESCE(:amount, amount),
			description = COALESCE(:description, description),
			frequency = COALESCE(:frequency, frequency),
			day_of_month = COALESCE(:day_of_month, day_of_month),
			day_of_week = COALESCE(:day_of_week, day_of_week),
			end_date = COALESCE(:end_date, end_date),
			is_active = COALESCE(:is_active, is_active),
			last_processed_date = COALESCE(:last_processed_date, last_processed_date),
			next_due_date = COALESCE(:next_due_date, next_due_date),
			updated_at = :updated_at
		WHERE id = :id
	`

	result, err := r.db.NamedExecContext(ctx, query, rt)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrTransactionNotFound
	}

	return nil
}

func (r *PostgresRepository) DeleteRecurring(ctx context.Context, id string) error {
	query := `DELETE FROM recurring_transactions WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrTransactionNotFound
	}

	return nil
}
