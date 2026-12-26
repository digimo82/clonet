package identity

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresAccounts maps an OIDC identity to a stable internal account UUID.
// Email is deliberately not part of the lookup or uniqueness contract.
type PostgresAccounts struct {
	pool *pgxpool.Pool
}

func NewPostgresAccounts(pool *pgxpool.Pool) *PostgresAccounts {
	return &PostgresAccounts{pool: pool}
}

func (a *PostgresAccounts) ResolveAccount(ctx context.Context, issuer, subject string) (string, error) {
	issuer, subject = strings.TrimSpace(issuer), strings.TrimSpace(subject)
	if a == nil || a.pool == nil || issuer == "" || subject == "" {
		return "", fmt.Errorf("account resolver and OIDC identity are required")
	}

	tx, err := a.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return "", fmt.Errorf("begin account identity transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Serialize concurrent first logins for the same external identity.
	lockKey := issuer + "\x00" + subject
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", lockKey); err != nil {
		return "", fmt.Errorf("lock account identity: %w", err)
	}

	var accountID, accountStatus string
	err = tx.QueryRow(ctx,
		"SELECT ai.account_id::text, a.status FROM account_identities ai JOIN accounts a ON a.id = ai.account_id WHERE ai.issuer = $1 AND ai.subject = $2",
		issuer, subject,
	).Scan(&accountID, &accountStatus)
	if err == nil {
		if accountStatus != "active" {
			return "", fmt.Errorf("CLONET account is not active")
		}
		if err := tx.Commit(ctx); err != nil {
			return "", fmt.Errorf("commit account identity lookup: %w", err)
		}
		return accountID, nil
	}
	if err != pgx.ErrNoRows {
		return "", fmt.Errorf("query account identity: %w", err)
	}

	if err := tx.QueryRow(ctx, "INSERT INTO accounts DEFAULT VALUES RETURNING id::text").Scan(&accountID); err != nil {
		return "", fmt.Errorf("create account: %w", err)
	}
	if _, err := tx.Exec(ctx,
		"INSERT INTO account_identities (account_id, issuer, subject) VALUES ($1, $2, $3)",
		accountID, issuer, subject,
	); err != nil {
		return "", fmt.Errorf("link OIDC identity: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit new account identity: %w", err)
	}
	return accountID, nil
}
