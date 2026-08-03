package shelfwatch

import (
	"context"
	"net/http"
)

// ReportsResource lists and generates reports.
type ReportsResource struct {
	client *Client
}

// List available reports for the project.
func (r *ReportsResource) List(ctx context.Context, projectID string) (map[string]any, error) {
	pid, err := r.client.project(projectID)
	if err != nil {
		return nil, err
	}
	params := dropNone(map[string]any{"project_id": pid})
	return r.client.Request(ctx, http.MethodGet, "/v2/reports", params)
}

// ReportsGenerateParams are query parameters for report generation.
type ReportsGenerateParams struct {
	StartDate any // string or time.Time (required), YYYY-MM-DD
	EndDate   any // string or time.Time (required), YYYY-MM-DD
	ProjectID string
}

// Generate a report by report_id (see List).
func (r *ReportsResource) Generate(ctx context.Context, reportID string, p ReportsGenerateParams) (map[string]any, error) {
	projectID, err := r.client.project(p.ProjectID)
	if err != nil {
		return nil, err
	}
	params := dropNone(map[string]any{
		"project_id": projectID,
		"report_id":  reportID,
		"start_date": FormatDay(p.StartDate),
		"end_date":   FormatDay(p.EndDate),
	})
	return r.client.Request(ctx, http.MethodGet, "/v2/reports/generate", params)
}
