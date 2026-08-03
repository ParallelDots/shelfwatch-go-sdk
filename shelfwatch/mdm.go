package shelfwatch

import (
	"context"
	"net/http"
)

// MDMResource accesses master data (stores, users, categories, brands, SKUs, schedules).
type MDMResource struct {
	client *Client
}

// MDMListParams are shared pagination / filter fields for MDM list endpoints.
type MDMListParams struct {
	ProjectID    string
	Limit        int
	Offset       int
	Q            string
	IncludeTotal *bool
}

func (p MDMListParams) limit() int {
	if p.Limit == 0 {
		return 100
	}
	return p.Limit
}

func (p MDMListParams) includeTotal() bool {
	if p.IncludeTotal != nil {
		return *p.IncludeTotal
	}
	return true
}

// MDMStoresParams filters store listings.
type MDMStoresParams struct {
	MDMListParams
	StoreCode any // string or []string
}

// Stores lists stores for the project.
func (r *MDMResource) Stores(ctx context.Context, p MDMStoresParams) (map[string]any, error) {
	projectID, err := r.client.project(p.ProjectID)
	if err != nil {
		return nil, err
	}
	params := map[string]any{
		"project_id":    projectID,
		"limit":         p.limit(),
		"offset":        p.Offset,
		"include_total": p.includeTotal(),
	}
	if csv := JoinCSV(p.StoreCode); csv != "" {
		params["store_code"] = csv
	}
	if p.Q != "" {
		params["q"] = p.Q
	}
	return r.client.Request(ctx, http.MethodGet, "/v2/mdm/stores", dropNone(params))
}

// MDMUsersParams filters user listings.
type MDMUsersParams struct {
	MDMListParams
	UserUUID any // string or []string
}

// Users lists users for the project.
func (r *MDMResource) Users(ctx context.Context, p MDMUsersParams) (map[string]any, error) {
	projectID, err := r.client.project(p.ProjectID)
	if err != nil {
		return nil, err
	}
	params := map[string]any{
		"project_id":    projectID,
		"limit":         p.limit(),
		"offset":        p.Offset,
		"include_total": p.includeTotal(),
	}
	if csv := JoinCSV(p.UserUUID); csv != "" {
		params["user_uuid"] = csv
	}
	if p.Q != "" {
		params["q"] = p.Q
	}
	return r.client.Request(ctx, http.MethodGet, "/v2/mdm/users", dropNone(params))
}

// MDMCategoriesParams filters category listings.
type MDMCategoriesParams struct {
	MDMListParams
	IncludeInactive bool
}

// Categories lists MDM categories for the project.
func (r *MDMResource) Categories(ctx context.Context, p MDMCategoriesParams) (map[string]any, error) {
	projectID, err := r.client.project(p.ProjectID)
	if err != nil {
		return nil, err
	}
	params := map[string]any{
		"project_id":       projectID,
		"limit":            p.limit(),
		"offset":           p.Offset,
		"include_inactive": p.IncludeInactive,
		"include_total":    p.includeTotal(),
	}
	if p.Q != "" {
		params["q"] = p.Q
	}
	return r.client.Request(ctx, http.MethodGet, "/v2/mdm/categories", dropNone(params))
}

// MDMBrandsParams filters brand listings.
type MDMBrandsParams struct {
	MDMListParams
	MDMCategoryID   any // string or []string
	BrandID         any // string or []string
	IncludeInactive bool
}

// Brands lists MDM brands for the project.
func (r *MDMResource) Brands(ctx context.Context, p MDMBrandsParams) (map[string]any, error) {
	projectID, err := r.client.project(p.ProjectID)
	if err != nil {
		return nil, err
	}
	params := map[string]any{
		"project_id":       projectID,
		"limit":            p.limit(),
		"offset":           p.Offset,
		"include_inactive": p.IncludeInactive,
		"include_total":    p.includeTotal(),
	}
	if csv := JoinCSV(p.MDMCategoryID); csv != "" {
		params["mdm_category_id"] = csv
	}
	if csv := JoinCSV(p.BrandID); csv != "" {
		params["brand_id"] = csv
	}
	if p.Q != "" {
		params["q"] = p.Q
	}
	return r.client.Request(ctx, http.MethodGet, "/v2/mdm/brands", dropNone(params))
}

// MDMSKUsParams filters SKU listings.
type MDMSKUsParams struct {
	MDMListParams
	MDMCategoryID   any // string or []string
	BrandID         any // string or []string
	SKUID           any // string or []string
	IncludeInactive bool
}

// SKUs lists MDM SKUs for the project.
func (r *MDMResource) SKUs(ctx context.Context, p MDMSKUsParams) (map[string]any, error) {
	projectID, err := r.client.project(p.ProjectID)
	if err != nil {
		return nil, err
	}
	params := map[string]any{
		"project_id":       projectID,
		"limit":            p.limit(),
		"offset":           p.Offset,
		"include_inactive": p.IncludeInactive,
		"include_total":    p.includeTotal(),
	}
	if csv := JoinCSV(p.MDMCategoryID); csv != "" {
		params["mdm_category_id"] = csv
	}
	if csv := JoinCSV(p.BrandID); csv != "" {
		params["brand_id"] = csv
	}
	if csv := JoinCSV(p.SKUID); csv != "" {
		params["sku_id"] = csv
	}
	if p.Q != "" {
		params["q"] = p.Q
	}
	return r.client.Request(ctx, http.MethodGet, "/v2/mdm/skus", dropNone(params))
}

// MDMSchedulesParams filters schedule listings.
type MDMSchedulesParams struct {
	StartDate    any // string or time.Time (required)
	EndDate      any // string or time.Time (required)
	ProjectID    string
	Limit        int
	Offset       int
	StoreCode    any // string or []string
	UserUUID     any // string or []string
	Frequency    string
	IncludeTotal *bool
}

// Schedules lists schedules (max 31-day range on start_datetime).
func (r *MDMResource) Schedules(ctx context.Context, p MDMSchedulesParams) (map[string]any, error) {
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
	if csv := JoinCSV(p.StoreCode); csv != "" {
		params["store_code"] = csv
	}
	if csv := JoinCSV(p.UserUUID); csv != "" {
		params["user_uuid"] = csv
	}
	if p.Frequency != "" {
		params["frequency"] = p.Frequency
	}
	return r.client.Request(ctx, http.MethodGet, "/v2/mdm/schedules", dropNone(params))
}
