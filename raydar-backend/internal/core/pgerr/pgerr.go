// Package pgerr is a thin layer over pgconn.PgError for the SQLSTATE codes
// we actually branch on.
package pgerr

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// PostgreSQL SQLSTATE codes — see https://www.postgresql.org/docs/current/errcodes-appendix.html.
const (
	CodeUniqueViolation     = "23505"
	CodeForeignKeyViolation = "23503"
)

// IsUniqueViolation reports whether err wraps a Postgres unique_violation.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == CodeUniqueViolation
}

// IsForeignKeyViolation reports whether err wraps a Postgres FK violation.
func IsForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == CodeForeignKeyViolation
}

// IsUniqueViolationOn reports whether err is a unique_violation tripping the
// named constraint. Use to disambiguate which of several unique indexes fired.
func IsUniqueViolationOn(err error, constraintName string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) &&
		pgErr.Code == CodeUniqueViolation &&
		pgErr.ConstraintName == constraintName
}
