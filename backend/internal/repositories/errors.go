package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("record not found")

// DuplicateError is returned on a unique constraint violation. Constraint names the index so
// services can tell "duplicate email" from "duplicate registration number".
type DuplicateError struct{ Constraint string }

func (e *DuplicateError) Error() string { return "duplicate value violates " + e.Constraint }

// CheckError is returned when a database rule (CHECK constraint or trigger) rejects a write.
// Message starts with the TN_* tag from the migration, e.g. "TN_NGO_NOT_VERIFIED: ...".
type CheckError struct{ Message string }

func (e *CheckError) Error() string { return e.Message }

// wrap converts GORM and PostgreSQL errors into the repository error types.
func wrap(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return &DuplicateError{Constraint: pg.ConstraintName}
		case "23514":
			return &CheckError{Message: pg.Message}
		}
	}
	return err
}

// Transactor runs a function inside one database transaction. Repositories called with the
// ctx passed to fn automatically join that transaction, so services stay free of GORM.
type Transactor interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type txKey struct{}

// GormTransactor is the PostgreSQL implementation.
type GormTransactor struct{ db *gorm.DB }

func NewTransactor(db *gorm.DB) *GormTransactor { return &GormTransactor{db: db} }

// Do begins a transaction (or joins the one already in ctx), commits on nil and rolls back on error.
func (t *GormTransactor) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx)
	}
	err := t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
	if err != nil {
		return fmt.Errorf("transaction: %w", err)
	}
	return nil
}

// conn returns the transaction stored in ctx, or the base connection.
func conn(ctx context.Context, base *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return base.WithContext(ctx)
}
