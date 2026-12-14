package clinical

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DashboardEpisodeCount struct {
	TypeCode string `json:"type_code"`
	Status   string `json:"status"`
	Count    int64  `json:"count"`
}

type DashboardSummary struct {
	FromDate         string                  `json:"from_date"`
	ToDate           string                  `json:"to_date"`
	EpisodesByStatus []DashboardEpisodeCount `json:"episodes_by_status"`
	Encounters       int64                   `json:"encounters"`
	Immunizations    int64                   `json:"immunizations"`
	KIPIReports      int64                   `json:"kipi_reports"`
}

func ClinicalDashboardSummary(ctx context.Context, pool *pgxpool.Pool, actorID string, start, end time.Time) (DashboardSummary, error) {
	if pool == nil || actorID == "" || start.IsZero() || end.IsZero() || !start.Before(end) || end.Sub(start) > 367*24*time.Hour {
		return DashboardSummary{}, ErrInvalidInput
	}
	allowed, err := dashboardScope(ctx, pool, actorID)
	if err != nil {
		return DashboardSummary{}, err
	}
	if !allowed {
		return DashboardSummary{}, ErrDashboardForbidden
	}
	var result DashboardSummary
	result.FromDate, result.ToDate = start.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02"), end.Add(-time.Nanosecond).In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
	rows, err := pool.Query(ctx, `
		SELECT e.type_code, e.status, count(*)
		FROM episode_of_care e JOIN facilities f ON f.id = e.managing_organization_id
		WHERE e.created_at >= $1 AND e.created_at < $2 AND e.deleted_at IS NULL
		  AND EXISTS (SELECT 1 FROM user_role_assignments ra WHERE ra.user_id = $3::uuid AND ra.is_active AND (
			(ra.role_code = 'kia.diy' AND ra.scope_region_id IS NULL AND ra.scope_facility_id IS NULL)
			OR (ra.role_code = 'kia.kabkota' AND ra.scope_region_id = f.region_id)
			OR (ra.role_code = 'kia.faskes' AND ra.scope_facility_id = f.id)))
		GROUP BY e.type_code, e.status ORDER BY e.type_code, e.status`, start, end, actorID)
	if err != nil {
		return DashboardSummary{}, fmt.Errorf("query dashboard episodes: %w", err)
	}
	result.EpisodesByStatus = make([]DashboardEpisodeCount, 0)
	for rows.Next() {
		var item DashboardEpisodeCount
		if err := rows.Scan(&item.TypeCode, &item.Status, &item.Count); err != nil {
			rows.Close()
			return DashboardSummary{}, fmt.Errorf("scan dashboard episodes: %w", err)
		}
		result.EpisodesByStatus = append(result.EpisodesByStatus, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return DashboardSummary{}, fmt.Errorf("iterate dashboard episodes: %w", err)
	}
	rows.Close()
	queries := []struct {
		sql    string
		target *int64
	}{
		{`SELECT count(*) FROM encounter e JOIN facilities f ON f.id = e.service_provider_id WHERE e.period_start >= $1 AND e.period_start < $2 AND e.deleted_at IS NULL AND EXISTS (SELECT 1 FROM user_role_assignments ra WHERE ra.user_id = $3::uuid AND ra.is_active AND ((ra.role_code = 'kia.diy' AND ra.scope_region_id IS NULL AND ra.scope_facility_id IS NULL) OR (ra.role_code = 'kia.kabkota' AND ra.scope_region_id = f.region_id) OR (ra.role_code = 'kia.faskes' AND ra.scope_facility_id = f.id)))`, &result.Encounters},
		{`SELECT count(*) FROM immunization i JOIN episode_of_care ep ON ep.id = i.episode_of_care_id JOIN facilities f ON f.id = ep.managing_organization_id WHERE i.occurrence_date_time >= $1 AND i.occurrence_date_time < $2 AND i.status = 'completed' AND i.deleted_at IS NULL AND EXISTS (SELECT 1 FROM user_role_assignments ra WHERE ra.user_id = $3::uuid AND ra.is_active AND ((ra.role_code = 'kia.diy' AND ra.scope_region_id IS NULL AND ra.scope_facility_id IS NULL) OR (ra.role_code = 'kia.kabkota' AND ra.scope_region_id = f.region_id) OR (ra.role_code = 'kia.faskes' AND ra.scope_facility_id = f.id)))`, &result.Immunizations},
		{`SELECT count(*) FROM kipi_event k JOIN immunization i ON i.id = k.immunization_id JOIN episode_of_care ep ON ep.id = i.episode_of_care_id JOIN facilities f ON f.id = ep.managing_organization_id WHERE k.occurred_at >= $1 AND k.occurred_at < $2 AND k.deleted_at IS NULL AND EXISTS (SELECT 1 FROM user_role_assignments ra WHERE ra.user_id = $3::uuid AND ra.is_active AND ((ra.role_code = 'kia.diy' AND ra.scope_region_id IS NULL AND ra.scope_facility_id IS NULL) OR (ra.role_code = 'kia.kabkota' AND ra.scope_region_id = f.region_id) OR (ra.role_code = 'kia.faskes' AND ra.scope_facility_id = f.id)))`, &result.KIPIReports},
	}
	for _, query := range queries {
		if err := pool.QueryRow(ctx, query.sql, start, end, actorID).Scan(query.target); err != nil {
			return DashboardSummary{}, fmt.Errorf("query clinical dashboard metric: %w", err)
		}
	}
	return result, nil
}

func dashboardScope(ctx context.Context, pool *pgxpool.Pool, actorID string) (bool, error) {
	var allowed bool
	err := pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM user_role_assignments
		WHERE user_id = $1::uuid AND is_active AND role_code IN ('kia.diy', 'kia.kabkota', 'kia.faskes'))`, actorID).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("load clinical dashboard scope: %w", err)
	}
	return allowed, nil
}

var ErrDashboardForbidden = errors.New("clinical dashboard access forbidden")
