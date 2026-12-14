package clinical

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CloseExpiredEpisodes closes active PNC episodes after day 42 and Neonatal
// episodes after day 28, using the Asia/Jakarta calendar date. The clinical
// episode dates remain dates; updated_at is recorded by PostgreSQL as UTC.
func CloseExpiredEpisodes(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	if pool == nil {
		return 0, fmt.Errorf("database pool is required")
	}
	tag, err := pool.Exec(ctx, `
		WITH due AS (
			SELECT id, period_start + CASE type_code WHEN 'PNC' THEN 42 ELSE 28 END AS close_date
			FROM episode_of_care
			WHERE type_code IN ('PNC', 'NEONATAL') AND status IN ('active', 'onhold') AND deleted_at IS NULL
			  AND (now() AT TIME ZONE 'Asia/Jakarta')::date >
			      period_start + CASE type_code WHEN 'PNC' THEN 42 ELSE 28 END
			ORDER BY period_start
			LIMIT 500
			FOR UPDATE SKIP LOCKED
		)
		UPDATE episode_of_care e
		SET status = 'finished', period_end = due.close_date, updated_at = now()
		FROM due
		WHERE e.id = due.id`)
	if err != nil {
		return 0, fmt.Errorf("close expired clinical episodes: %w", err)
	}
	return tag.RowsAffected(), nil
}

// RunEpisodeCloser checks the clinical episode expiry rules once at startup
// and then at the requested interval until ctx is cancelled.
func RunEpisodeCloser(ctx context.Context, pool *pgxpool.Pool, interval time.Duration, onError func(error)) {
	if pool == nil || interval <= 0 {
		return
	}
	closeDue := func() {
		for ctx.Err() == nil {
			closed, err := CloseExpiredEpisodes(ctx, pool)
			if err != nil {
				if onError != nil {
					onError(err)
				}
				return
			}
			if closed < 500 {
				return
			}
		}
	}
	closeDue()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			closeDue()
		}
	}
}
