package shelfwatch_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ParallelDots/shelfwatch-go-sdk/shelfwatch"
)

func boolPtr(v bool) *bool { return &v }

func newTestClient(t *testing.T, handler http.Handler, opts shelfwatch.Options) *shelfwatch.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	opts.BaseURL = server.URL
	if opts.APIKey == "" && opts.ClientID == "" {
		opts.APIKey = "swpk_test"
	}
	if opts.ProjectID == "" {
		opts.ProjectID = "proj-1"
	}

	client, err := shelfwatch.New(opts)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestListVisitsSendsAuthAndParams(t *testing.T) {
	var gotAuth, gotURL string
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotURL = r.URL.String()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":    true,
			"data":       []any{},
			"pagination": map[string]any{"has_more": false},
		})
	}), shelfwatch.Options{})

	result, err := client.Visits.List(context.Background(), shelfwatch.VisitsListParams{
		StartDate:   "2026-07-01",
		EndDate:     "2026-07-31",
		VisitStatus: []string{"completed", "inprogress"},
		StoreCode:   "S1",
		HasImages:   boolPtr(true),
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if result["success"] != true {
		t.Fatalf("success=%v", result["success"])
	}
	if gotAuth != "Bearer swpk_test" {
		t.Fatalf("Authorization=%q", gotAuth)
	}
	if !strings.Contains(gotURL, "project_id=proj-1") {
		t.Fatalf("missing project_id in %s", gotURL)
	}
	if !strings.Contains(gotURL, "visit_status=completed%2Cinprogress") &&
		!strings.Contains(gotURL, "visit_status="+url.QueryEscape("completed,inprogress")) {
		t.Fatalf("missing visit_status in %s", gotURL)
	}
	if !strings.Contains(gotURL, "has_images=true") {
		t.Fatalf("missing has_images in %s", gotURL)
	}
}

func TestGetVisitWithKPIs(t *testing.T) {
	visitUUID := "visit-abc"
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/visits/"+visitUUID {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if r.URL.Query().Get("include_kpis") != "true" {
			t.Fatalf("include_kpis=%s", r.URL.Query().Get("include_kpis"))
		}
		if r.URL.Query().Get("kpi_level") != "breakdown" {
			t.Fatalf("kpi_level=%s", r.URL.Query().Get("kpi_level"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data":    map[string]any{"visit_uuid": visitUUID, "kpis": []any{}},
		})
	}), shelfwatch.Options{})

	data, err := client.Visits.Get(context.Background(), visitUUID, shelfwatch.VisitsGetParams{
		IncludeKPIs: true,
		KPILevel:    "breakdown",
	})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	inner := data["data"].(map[string]any)
	if inner["visit_uuid"] != visitUUID {
		t.Fatalf("visit_uuid=%v", inner["visit_uuid"])
	}
}

func TestMDMAndReports(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/v2/mdm/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": []any{}})
		case r.URL.Path == "/v2/reports":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data":    []any{map[string]any{"report_id": "visit-level"}},
				"count":   float64(1),
			})
		case r.URL.Path == "/v2/reports/generate":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data":    map[string]any{"report_id": "visit-level", "rows": []any{}},
			})
		default:
			http.NotFound(w, r)
		}
	}), shelfwatch.Options{})

	ctx := context.Background()
	for _, fn := range []func() (map[string]any, error){
		func() (map[string]any, error) { return client.MDM.Stores(ctx, shelfwatch.MDMStoresParams{}) },
		func() (map[string]any, error) { return client.MDM.Users(ctx, shelfwatch.MDMUsersParams{}) },
		func() (map[string]any, error) { return client.MDM.Categories(ctx, shelfwatch.MDMCategoriesParams{}) },
		func() (map[string]any, error) {
			return client.MDM.Brands(ctx, shelfwatch.MDMBrandsParams{MDMCategoryID: "cat-1"})
		},
		func() (map[string]any, error) { return client.MDM.SKUs(ctx, shelfwatch.MDMSKUsParams{}) },
		func() (map[string]any, error) {
			return client.MDM.Schedules(ctx, shelfwatch.MDMSchedulesParams{
				StartDate: "2026-07-01",
				EndDate:   "2026-07-31",
			})
		},
	} {
		res, err := fn()
		if err != nil {
			t.Fatalf("mdm call: %v", err)
		}
		if res["success"] != true {
			t.Fatalf("expected success, got %#v", res)
		}
	}

	reports, err := client.Reports.List(ctx, "")
	if err != nil {
		t.Fatalf("reports.list: %v", err)
	}
	if reports["count"] != float64(1) {
		t.Fatalf("count=%v", reports["count"])
	}

	generated, err := client.Reports.Generate(ctx, "visit-level", shelfwatch.ReportsGenerateParams{
		StartDate: "2026-07-01",
		EndDate:   "2026-07-07",
	})
	if err != nil {
		t.Fatalf("reports.generate: %v", err)
	}
	data := generated["data"].(map[string]any)
	if data["report_id"] != "visit-level" {
		t.Fatalf("report_id=%v", data["report_id"])
	}
}

func TestOAuthTokenRefresh(t *testing.T) {
	var tokenCalls, visitCalls atomic.Int32
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/oauth/token":
			tokenCalls.Add(1)
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
				t.Fatalf("content-type=%s", r.Header.Get("Content-Type"))
			}
			body, _ := io.ReadAll(r.Body)
			form, _ := url.ParseQuery(string(body))
			if form.Get("grant_type") != "client_credentials" {
				t.Fatalf("grant_type=%s", form.Get("grant_type"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "jwt-token",
				"token_type":   "Bearer",
				"expires_in":   3600,
			})
		case "/v2/visits":
			visitCalls.Add(1)
			if r.Header.Get("Authorization") != "Bearer jwt-token" {
				t.Fatalf("Authorization=%s", r.Header.Get("Authorization"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": []any{}})
		default:
			http.NotFound(w, r)
		}
	}), shelfwatch.Options{
		APIKey:       "",
		ClientID:     "swoc_id",
		ClientSecret: "swocs_secret",
	})

	ctx := context.Background()
	for i := 0; i < 2; i++ {
		_, err := client.Visits.List(ctx, shelfwatch.VisitsListParams{
			StartDate: "2026-07-01",
			EndDate:   "2026-07-07",
		})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
	}
	if tokenCalls.Load() != 1 {
		t.Fatalf("tokenCalls=%d", tokenCalls.Load())
	}
	if visitCalls.Load() != 2 {
		t.Fatalf("visitCalls=%d", visitCalls.Load())
	}
}

func TestErrorMapping(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/visits/x":
			w.WriteHeader(404)
			_ = json.NewEncoder(w).Encode(map[string]any{"detail": "Visit not found"})
		case "/v2/mdm/stores":
			w.WriteHeader(403)
			_ = json.NewEncoder(w).Encode(map[string]any{"detail": "Forbidden for project"})
		case "/v2/reports":
			w.WriteHeader(401)
			_ = json.NewEncoder(w).Encode(map[string]any{"detail": "Invalid credential"})
		case "/v2/mdm/users":
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(map[string]any{"detail": "project_id is required"})
		case "/v2/mdm/skus":
			w.WriteHeader(503)
			_ = json.NewEncoder(w).Encode(map[string]any{"detail": "Unavailable"})
		default:
			http.NotFound(w, r)
		}
	}), shelfwatch.Options{})

	ctx := context.Background()

	_, err := client.Visits.Get(ctx, "x", shelfwatch.VisitsGetParams{})
	if _, ok := err.(*shelfwatch.NotFoundError); !ok {
		t.Fatalf("expected NotFoundError, got %T %v", err, err)
	}
	if !strings.Contains(err.Error(), "Visit not found") {
		t.Fatalf("message=%v", err)
	}

	_, err = client.MDM.Stores(ctx, shelfwatch.MDMStoresParams{})
	if _, ok := err.(*shelfwatch.ForbiddenError); !ok {
		t.Fatalf("expected ForbiddenError, got %T", err)
	}

	_, err = client.Reports.List(ctx, "")
	if _, ok := err.(*shelfwatch.AuthenticationError); !ok {
		t.Fatalf("expected AuthenticationError, got %T", err)
	}

	_, err = client.MDM.Users(ctx, shelfwatch.MDMUsersParams{})
	if _, ok := err.(*shelfwatch.ValidationError); !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}

	_, err = client.MDM.SKUs(ctx, shelfwatch.MDMSKUsParams{})
	if _, ok := err.(*shelfwatch.ServerError); !ok {
		t.Fatalf("expected ServerError, got %T", err)
	}
}

func TestConstructorValidation(t *testing.T) {
	if _, err := shelfwatch.New(shelfwatch.Options{}); err == nil {
		t.Fatal("expected error for empty options")
	}
	if _, err := shelfwatch.New(shelfwatch.Options{
		APIKey: "k", ClientID: "c", ClientSecret: "s",
	}); err == nil {
		t.Fatal("expected error for both auth modes")
	}
	if _, err := shelfwatch.New(shelfwatch.Options{ClientID: "c"}); err == nil {
		t.Fatal("expected error for partial oauth")
	}

	client, err := shelfwatch.New(shelfwatch.Options{APIKey: "k", ProjectID: ""})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer client.Close()
	_, err = client.Visits.List(context.Background(), shelfwatch.VisitsListParams{
		StartDate: "2026-07-01",
		EndDate:   "2026-07-07",
	})
	if _, ok := err.(*shelfwatch.ValidationError); !ok {
		t.Fatalf("expected ValidationError for missing project, got %T %v", err, err)
	}
}
