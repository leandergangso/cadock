package sqlerr

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNoRows              = errors.New("no rows in result set")
	ErrUniqueViolation     = errors.New("unique constraint violation")
	ErrForeignKeyViolation = errors.New("foreign key violation")
	ErrCheckViolation      = errors.New("check constraint violation")
	ErrNotNullViolation    = errors.New("not null violation")
	ErrDeadlockDetected    = errors.New("deadlock detected")
	ErrUndefinedTable      = errors.New("undefined table")
	ErrUnknown             = errors.New("unknown database error")
)

// WrapPgError inspects a pgx error and returns a wrapped error.
func WrapPgError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return errors.Join(err, ErrUniqueViolation)
		case "23503":
			return errors.Join(err, ErrForeignKeyViolation)
		case "23514":
			return errors.Join(err, ErrCheckViolation)
		case "23502":
			return errors.Join(err, ErrNotNullViolation)
		case "40P01":
			return errors.Join(err, ErrDeadlockDetected)
		case "42P01":
			return errors.Join(err, ErrUndefinedTable)
		default:
			return err
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.Join(err, ErrNoRows)
	}
	return err
}
