package repository

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
)

func (p *Postgres) PlanProgress(ctx context.Context, planID string) (domain.PlanProgress, error) {
	return planProgress(ctx, p.pool, planID)
}

func planProgress(ctx context.Context, q sqler, planID string) (domain.PlanProgress, error) {
	var progress domain.PlanProgress
	progress.PlanID = planID
	err := q.QueryRow(ctx, `SELECT
		count(DISTINCT sites.id),
		COALESCE(sum(sites.required_samples),0),
		count(*) FILTER (WHERE samples.status='collected'),
		count(*) FILTER (WHERE samples.status='received'),
		count(*) FILTER (WHERE samples.status='testing'),
		count(*) FILTER (WHERE samples.status='approved'),
		count(*) FILTER (WHERE samples.status='rejected'),
		count(*) FILTER (WHERE samples.status='disposed')
		FROM sampling_sites sites LEFT JOIN samples ON samples.site_id=sites.id
		WHERE sites.plan_id=$1`, planID).Scan(&progress.Sites, &progress.Required, &progress.Collected, &progress.Received, &progress.Testing, &progress.Approved, &progress.Rejected, &progress.Disposed)
	if err != nil {
		return domain.PlanProgress{}, fmt.Errorf("plan progress: %w", err)
	}
	return progress, nil
}
