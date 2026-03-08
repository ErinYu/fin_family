package ledger

import (
	"context"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/finfamily/backend/pkg/database"
)

var (
	ErrLedgerNotFound       = errors.New("ledger not found")
	ErrAlreadyMember        = errors.New("user is already a member")
	ErrInvalidInviteCode     = errors.New("invalid or expired invite code")
	ErrCannotRemoveOwner     = errors.New("cannot remove owner from ledger")
)

type Repository interface {
	Create(ctx context.Context, ledger *Ledger) error
	FindByID(ctx context.Context, id string) (*Ledger, error)
	FindByOwner(ctx context.Context, ownerID string) ([]*Ledger, error)
	Update(ctx context.Context, ledger *Ledger) error
	Delete(ctx context.Context, id string) error

	AddMember(ctx context.Context, member *LedgerMember) error
	GetMembers(ctx context.Context, ledgerID string) ([]*LedgerMember, error)
	RemoveMember(ctx context.Context, ledgerID, userID string) error
	GetUserLedgers(ctx context.Context, userID string) ([]*Ledger, error)

	CreateInviteCode(ctx context.Context, invite *InviteCode) error
	FindInviteCode(ctx context.Context, code string) (*InviteCode, error)
	AcceptInviteCode(ctx context.Context, code, userID string) error
}

type PostgresRepository struct {
	db *sqlx.DB
}

func NewPostgresRepository(db *sqlx.DB) Repository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, ledger *Ledger) error {
	ledger.ID = database.GetUUID()
	ledger.CreatedAt = time.Now()
	ledger.UpdatedAt = time.Now()

	query := `
		INSERT INTO ledgers (id, owner_id, name, type, settings, created_at, updated_at)
		VALUES (:id, :owner_id, :name, :type, :settings, :created_at, :updated_at)
		RETURNING *
	`

	rows, err := r.db.NamedQueryContext(ctx, query, ledger)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		return rows.StructScan(ledger)
	}

	return errors.New("failed to create ledger")
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (*Ledger, error) {
	var ledger Ledger
	query := `SELECT * FROM ledgers WHERE id = $1`
	err := r.db.GetContext(ctx, &ledger, query, id)
	if err != nil {
		return nil, ErrLedgerNotFound
	}
	return &ledger, nil
}

func (r *PostgresRepository) FindByOwner(ctx context.Context, ownerID string) ([]*Ledger, error) {
	var ledgers []*Ledger
	query := `SELECT * FROM ledgers WHERE owner_id = $1 ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &ledgers, query, ownerID)
	return ledgers, err
}

func (r *PostgresRepository) Update(ctx context.Context, ledger *Ledger) error {
	ledger.UpdatedAt = time.Now()

	query := `
		UPDATE ledgers
		SET name = COALESCE(:name, name),
			settings = COALESCE(:settings, settings),
			updated_at = :updated_at
		WHERE id = :id
	`

	result, err := r.db.NamedExecContext(ctx, query, ledger)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrLedgerNotFound
	}

	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM ledgers WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrLedgerNotFound
	}

	return nil
}

func (r *PostgresRepository) AddMember(ctx context.Context, member *LedgerMember) error {
	member.ID = database.GetUUID()
	member.JoinedAt = time.Now()

	query := `
		INSERT INTO ledger_members (id, ledger_id, user_id, role, joined_at)
		VALUES (:id, :ledger_id, :user_id, :role, :joined_at)
	`

	_, err := r.db.NamedExecContext(ctx, query, member)
	if err != nil {
		return ErrAlreadyMember
	}

	return nil
}

func (r *PostgresRepository) GetMembers(ctx context.Context, ledgerID string) ([]*LedgerMember, error) {
	var members []*LedgerMember
	query := `
		SELECT lm.* FROM ledger_members lm
		WHERE lm.ledger_id = $1
		ORDER BY lm.joined_at ASC
	`
	err := r.db.SelectContext(ctx, &members, query, ledgerID)
	return members, err
}

func (r *PostgresRepository) RemoveMember(ctx context.Context, ledgerID, userID string) error {
	// First check if user is the owner
	var ownerID string
	checkQuery := `SELECT owner_id FROM ledgers WHERE id = $1`
	err := r.db.GetContext(ctx, &ownerID, checkQuery, ledgerID)
	if err != nil {
		return ErrLedgerNotFound
	}

	if ownerID == userID {
		return ErrCannotRemoveOwner
	}

	query := `DELETE FROM ledger_members WHERE ledger_id = $1 AND user_id = $2`
	result, err := r.db.ExecContext(ctx, query, ledgerID, userID)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("member not found")
	}

	return nil
}

func (r *PostgresRepository) GetUserLedgers(ctx context.Context, userID string) ([]*Ledger, error) {
	var ledgers []*Ledger
	query := `
		SELECT DISTINCT l.* FROM ledgers l
		LEFT JOIN ledger_members lm ON l.id = lm.ledger_id
		WHERE l.owner_id = $1 OR lm.user_id = $1
		ORDER BY l.created_at DESC
	`
	err := r.db.SelectContext(ctx, &ledgers, query, userID)
	return ledgers, err
}

func (r *PostgresRepository) CreateInviteCode(ctx context.Context, invite *InviteCode) error {
	invite.ID = database.GetUUID()
	invite.CreatedAt = time.Now()

	query := `
		INSERT INTO invite_codes (id, ledger_id, code, created_by, expires_at, created_at)
		VALUES (:id, :ledger_id, :code, :created_by, :expires_at, :created_at)
	`

	_, err := r.db.NamedExecContext(ctx, query, invite)
	return err
}

func (r *PostgresRepository) FindInviteCode(ctx context.Context, code string) (*InviteCode, error) {
	var invite InviteCode
	query := `SELECT * FROM invite_codes WHERE code = $1 AND expires_at > NOW() AND accepted_at IS NULL`
	err := r.db.GetContext(ctx, &invite, query, code)
	if err != nil {
		return nil, ErrInvalidInviteCode
	}
	return &invite, nil
}

func (r *PostgresRepository) AcceptInviteCode(ctx context.Context, code, userID string) error {
	now := time.Now()
	query := `
		UPDATE invite_codes
		SET accepted_by = $2, accepted_at = $3
		WHERE code = $1 AND expires_at > NOW() AND accepted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, code, userID, now)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrInvalidInviteCode
	}

	return nil
}
