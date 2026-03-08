package budget

import (
	"context"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/finfamily/backend/pkg/database"
)

var (
	ErrBudgetNotFound = errors.New("budget not found")
)

type Repository interface {
	Create(ctx context.Context, budget *Budget) error
	FindByID(ctx context.Context, id string) (*Budget, error)
	FindByLedger(ctx context.Context, ledgerID string, includeSpent bool) ([]*Budget, error)
	Update(ctx context.Context, budget *Budget) error
	Delete(ctx context.Context, id string) error
	GetActiveBudgets(ctx context.Context) ([]*Budget, error)
}

type PostgresRepository struct {
	db *sqlx.DB
}

func NewPostgresRepository(db *sqlx.DB) Repository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, budget *Budget) error {
	budget.ID = database.GetUUID()
	budget.CreatedAt = time.Now()
	budget.UpdatedAt = time.Now()

	query := `
		INSERT INTO budgets (id, ledger_id, category_id, name, amount, period_type, start_date, end_date, alert_threshold, rollover, created_at, updated_at)
		VALUES (:id, :ledger_id, :category_id, :name, :amount, :period_type, :start_date, :end_date, :alert_threshold, :rollover, :created_at, :updated_at)
		RETURNING *
	`

	rows, err := r.db.NamedQueryContext(ctx, query, budget)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		return rows.StructScan(budget)
	}

	return errors.New("failed to create budget")
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (*Budget, error) {
	var budget Budget
	query := `
		SELECT b.*,
			COALESCE(SUM(t.amount), 0) as spent,
			c.name as category_name
		FROM budgets b
		LEFT JOIN transactions t ON b.id = t.budget_id AND t.type = 'expense'
		LEFT JOIN categories c ON b.category_id = c.id
		WHERE b.id = $1
		GROUP BY b.id, c.name
	`
	err := r.db.GetContext(ctx, &budget, query, id)
	if err != nil {
		return nil, ErrBudgetNotFound
	}
	return &budget, nil
}

func (r *PostgresRepository) FindByLedger(ctx context.Context, ledgerID string, includeSpent bool) ([]*Budget, error) {
	var budgets []*Budget

	if includeSpent {
		query := `
			SELECT b.*,
				COALESCE(SUM(
					CASE WHEN t.type = 'expense' AND t.occurred_at >= b.start_date
					AND (b.end_date IS NULL OR t.occurred_at <= b.end_date)
					THEN t.amount ELSE 0 END
				), 0) as spent,
				c.name as category_name
			FROM budgets b
			LEFT JOIN transactions t ON (
				(t.category_id = b.category_id OR b.category_id IS NULL)
				AND t.ledger_id = b.ledger_id
				AND t.occurred_at >= b.start_date
				AND (b.end_date IS NULL OR t.occurred_at <= b.end_date)
			)
			LEFT JOIN categories c ON b.category_id = c.id
			WHERE b.ledger_id = $1
			GROUP BY b.id, c.name
			ORDER BY b.created_at DESC
		`
		err := r.db.SelectContext(ctx, &budgets, query, ledgerID)
		return budgets, err
	}

	query := `
		SELECT b.*, c.name as category_name
		FROM budgets b
		LEFT JOIN categories c ON b.category_id = c.id
		WHERE b.ledger_id = $1
		ORDER BY b.created_at DESC
	`
	err := r.db.SelectContext(ctx, &budgets, query, ledgerID)
	return budgets, err
}

func (r *PostgresRepository) Update(ctx context.Context, budget *Budget) error {
	budget.UpdatedAt = time.Now()

	query := `
		UPDATE budgets
		SET
			category_id = COALESCE(:category_id, category_id),
			name = COALESCE(:name, name),
			amount = COALESCE(:amount, amount),
			period_type = COALESCE(:period_type, period_type),
			start_date = COALESCE(:start_date, start_date),
			end_date = COALESCE(:end_date, end_date),
			alert_threshold = COALESCE(:alert_threshold, alert_threshold),
			rollover = COALESCE(:rollover, rollover),
			updated_at = :updated_at
		WHERE id = :id
	`

	result, err := r.db.NamedExecContext(ctx, query, budget)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrBudgetNotFound
	}

	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM budgets WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrBudgetNotFound
	}

	return nil
}

func (r *PostgresRepository) GetActiveBudgets(ctx context.Context) ([]*Budget, error) {
	var budgets []*Budget
	query := `
		SELECT b.*,
			COALESCE(SUM(t.amount), 0) as spent
		FROM budgets b
		LEFT JOIN transactions t ON b.category_id = t.category_id AND t.type = 'expense'
		WHERE b.start_date <= CURRENT_DATE
		AND (b.end_date IS NULL OR b.end_date >= CURRENT_DATE)
		GROUP BY b.id
	`
	err := r.db.SelectContext(ctx, &budgets, query)
	return budgets, err
}
