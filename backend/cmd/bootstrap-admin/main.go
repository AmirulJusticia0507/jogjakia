package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	subject := strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_SSO_SUBJECT"))
	if databaseURL == "" || subject == "" {
		log.Fatal("DATABASE_URL and BOOTSTRAP_ADMIN_SSO_SUBJECT are required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("configure database: %v", err)
	}
	defer pool.Close()
	if err := bootstrap(ctx, pool, subject); err != nil {
		log.Fatal(err)
	}
	log.Print("initial DIY administrator role ensured")
}

func bootstrap(ctx context.Context, pool *pgxpool.Pool, subject string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(8472319001)`); err != nil {
		return err
	}

	var userID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM users WHERE sso_subject = $1 AND user_type = 'ASN_DIY' FOR UPDATE`, subject).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("SSO subject has no authenticated ASN account; sign in with the intended admin account first")
	}
	if err != nil {
		return err
	}

	var currentAdmin string
	err = tx.QueryRow(ctx, `SELECT user_id::text FROM user_role_assignments WHERE role_code = 'kia.diy' AND is_active LIMIT 1 FOR UPDATE`).Scan(&currentAdmin)
	if err == nil {
		if currentAdmin != userID {
			return errors.New("an active DIY administrator already exists; refusing to replace it")
		}
		return tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO user_role_assignments (user_id, role_code, assigned_by) VALUES ($1::uuid, 'kia.diy', $1::uuid)`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
