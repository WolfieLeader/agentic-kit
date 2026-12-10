package a

import (
	"context"
	"database/sql"

	"pgconn"
)

type Pool interface {
	Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error)
}

type Queries interface {
	UpdateUserEmail(ctx context.Context, id string) (pgconn.CommandTag, error)
	DeleteSession(ctx context.Context, id string) (sql.Result, error)
	InsertAuditLog(ctx context.Context, msg string) (pgconn.CommandTag, error)
}

func bad(ctx context.Context, p Pool, db *sql.DB, q Queries) error {
	_, err := p.Exec(ctx, "UPDATE users SET active = false WHERE id = $1", 1) // want "discarding pgconn.CommandTag from UPDATE/DELETE"
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, "DELETE FROM sessions WHERE id = $1", 1) // want "discarding sql.Result from UPDATE/DELETE"
	if err != nil {
		return err
	}

	_, err = q.UpdateUserEmail(ctx, "u1") // want "discarding pgconn.CommandTag from UPDATE/DELETE"
	if err != nil {
		return err
	}

	_, err = q.DeleteSession(ctx, "s1") // want "discarding sql.Result from UPDATE/DELETE"
	return err
}

func good(ctx context.Context, p Pool, db *sql.DB, q Queries) error {
	tag, err := p.Exec(ctx, "UPDATE users SET active = false WHERE id = $1", 1)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}

	res, err := db.ExecContext(ctx, "DELETE FROM sessions WHERE id = $1", 1)
	if err != nil {
		return err
	}

	_, _ = res.RowsAffected()

	// INSERT and DDL legitimately ignore CommandTag.
	_, err = p.Exec(ctx, "INSERT INTO audit (msg) VALUES ($1)", "ok")
	if err != nil {
		return err
	}

	_, err = q.InsertAuditLog(ctx, "ok")
	return err
}
