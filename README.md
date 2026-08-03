# ShelfWatch Go SDK

Official Go client for [ShelfWatch APIs v2](https://api.shelfwatch.io).

```bash
go get github.com/ParallelDots/shelfwatch-go-sdk/shelfwatch
```

Requires Go 1.22 or newer.

## Quick start

Create credentials in ShelfWatch Console → **Integrations**, then:

```go
package main

import (
	"context"
	"fmt"

	"github.com/ParallelDots/shelfwatch-go-sdk/shelfwatch"
)

func main() {
	client, err := shelfwatch.New(shelfwatch.Options{
		APIKey:    "swpk_…",
		ProjectID: "PROJECT_UUID",
	})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	visits, err := client.Visits.List(context.Background(), shelfwatch.VisitsListParams{
		StartDate: "2026-07-01",
		EndDate:   "2026-07-31",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(visits["data"])

	rows := visits["data"].([]any)
	first := rows[0].(map[string]any)
	detail, err := client.Visits.Get(context.Background(), first["visit_uuid"].(string), shelfwatch.VisitsGetParams{
		IncludeKPIs: true,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(detail)
}
```

### OAuth client credentials

```go
client, err := shelfwatch.New(shelfwatch.Options{
	ClientID:     "swoc_…",
	ClientSecret: "swocs_…",
	ProjectID:    "PROJECT_UUID",
})
// Access tokens are fetched and refreshed automatically.
```

## API coverage

| Resource | Methods |
|----------|---------|
| `client.Visits` | `List`, `Get` |
| `client.MDM` | `Stores`, `Users`, `Categories`, `Brands`, `SKUs`, `Schedules` |
| `client.Reports` | `List`, `Generate` |

Filters that accept multiple values can be passed as a comma-separated string or a `[]string`:

```go
client.Visits.List(ctx, shelfwatch.VisitsListParams{
	StartDate:   "2026-07-01",
	EndDate:     "2026-07-31",
	VisitStatus: []string{"completed"},
	StoreCode:   []string{"S001", "S002"},
})

stores, _ := client.MDM.Stores(ctx, shelfwatch.MDMStoresParams{Q: "delhi"})
reports, _ := client.Reports.List(ctx, "")
rows, _ := client.Reports.Generate(ctx, "visit-level", shelfwatch.ReportsGenerateParams{
	StartDate: "2026-07-01",
	EndDate:   "2026-07-07",
})
_, _, _ = stores, reports, rows
```

Full HTTP reference: ShelfWatch Console → **Help and Support**, or the [apis-v2 docs](https://github.com/ParallelDots/apis-v2).

## Errors

Typed errors map to HTTP status codes:

| Error | Status |
|-------|--------|
| `*ValidationError` | 400 |
| `*AuthenticationError` | 401 |
| `*ForbiddenError` | 403 |
| `*NotFoundError` | 404 |
| `*RateLimitError` | 429 |
| `*ServerError` | 5xx |
| `*Error` | other |

```go
_, err := client.Visits.Get(ctx, "missing-uuid", shelfwatch.VisitsGetParams{})
if nf, ok := err.(*shelfwatch.NotFoundError); ok {
	fmt.Println(nf.StatusCode, nf.Message)
}
```

## Development

```bash
go test ./...
go build ./...
```

## Publish to the Go module proxy

Tag a release and push it so [pkg.go.dev](https://pkg.go.dev) can index the module:

```bash
./scripts/publish.sh --dry-run   # test only
./scripts/publish.sh             # create and push git tag v0.1.0
```

Bump `Version` in `shelfwatch/version.go` (and the User-Agent) before each release, then update the tag accordingly.
