package shelfwatch

import (
	"context"
	"net/http"
)

// VisitsResource lists and fetches visits.
type VisitsResource struct {
	client *Client
}

// VisitsListParams are query parameters for listing visits.
type VisitsListParams struct {
	StartDate    any // string or time.Time (required)
	EndDate      any // string or time.Time (required)
	ProjectID    string
	Limit        int
	Offset       int
	UserUUID     any // string or []string
	StoreCode    any // string or []string
	VisitStatus  any // string or []string
	HasImages    *bool
	HasSurvey    *bool
	IncludeTotal *bool
}

// List visits for a project (max 31-day range).
func (r *VisitsResource) List(ctx context.Context, p VisitsListParams) (map[string]any, error) {
	projectID, err := r.client.project(p.ProjectID)
	if err != nil {
		return nil, err
	}
	limit := p.Limit
	if limit == 0 {
		limit = 100
	}
	includeTotal := true
	if p.IncludeTotal != nil {
		includeTotal = *p.IncludeTotal
	}

	params := map[string]any{
		"project_id":    projectID,
		"start_date":    FormatDate(p.StartDate),
		"end_date":      FormatDate(p.EndDate),
		"limit":         limit,
		"offset":        p.Offset,
		"include_total": includeTotal,
	}
	if csv := JoinCSV(p.UserUUID); csv != "" {
		params["user_uuid"] = csv
	}
	if csv := JoinCSV(p.StoreCode); csv != "" {
		params["store_code"] = csv
	}
	if csv := JoinCSV(p.VisitStatus); csv != "" {
		params["visit_status"] = csv
	}
	if p.HasImages != nil {
		params["has_images"] = *p.HasImages
	}
	if p.HasSurvey != nil {
		params["has_survey"] = *p.HasSurvey
	}

	return r.client.Request(ctx, http.MethodGet, "/v2/visits", dropNone(params))
}

// VisitsGetParams are query parameters for fetching a visit.
type VisitsGetParams struct {
	ProjectID   string
	IncludeKPIs bool
	KPILevel    string
	TemplateID  string
	Category    string
}

// Get visit details (images, survey; optionally KPIs or a template).
func (r *VisitsResource) Get(ctx context.Context, visitUUID string, p VisitsGetParams) (map[string]any, error) {
	projectID, err := r.client.project(p.ProjectID)
	if err != nil {
		return nil, err
	}
	kpiLevel := p.KPILevel
	if kpiLevel == "" {
		kpiLevel = "topline"
	}
	params := map[string]any{
		"project_id":   projectID,
		"include_kpis": p.IncludeKPIs,
		"kpi_level":    kpiLevel,
	}
	if p.TemplateID != "" {
		params["template_id"] = p.TemplateID
	}
	if p.Category != "" {
		params["category"] = p.Category
	}
	return r.client.Request(ctx, http.MethodGet, "/v2/visits/"+visitUUID, dropNone(params))
}
