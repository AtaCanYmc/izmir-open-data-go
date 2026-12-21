package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	izmir "github.com/AtaCanYmc/izmir-open-data-go"
	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type searchPackagesInput struct {
	Query string `json:"query" jsonschema:"Search query for CKAN datasets"`
	Rows  int    `json:"rows,omitempty" jsonschema:"Maximum number of datasets to return (default 10, max 50)"`
	Start int    `json:"start,omitempty" jsonschema:"Offset for pagination"`
}

type getPackageInput struct {
	ID string `json:"id" jsonschema:"CKAN package ID or slug name"`
}

type searchDatastoreInput struct {
	ResourceID string `json:"resource_id" jsonschema:"CKAN datastore resource UUID"`
	Query      string `json:"query,omitempty" jsonschema:"Optional full-text query"`
	Limit      int    `json:"limit,omitempty" jsonschema:"Maximum rows to return (default 25, max 100)"`
	Offset     int    `json:"offset,omitempty" jsonschema:"Row offset"`
}

type getPathInput struct {
	Path string `json:"path" jsonschema:"Relative API path (e.g. izsu/subeler or AcikVeriIzsu/tarife-listesi)"`
}

type emptyInput struct{}

type approachingBusesInput struct {
	DurakID int `json:"durak_id" jsonschema:"ESHOT bus stop ID"`
}

func main() {
	var (
		httpAddr string
		timeout  time.Duration
		maxBytes int64
	)
	flag.StringVar(&httpAddr, "http", "", "Listen address for Streamable HTTP transport (e.g. :8080); empty uses STDIO")
	flag.DurationVar(&timeout, "timeout", 30*time.Second, "Upstream API request timeout")
	flag.Int64Var(&maxBytes, "max-bytes", 2<<20, "Maximum upstream response size in bytes")
	flag.Parse()

	sdk := izmir.New(
		client.WithHTTPClient(&http.Client{Timeout: timeout}),
		client.WithMaxResponseBytes(maxBytes),
	)
	server := newMCPServer(sdk)

	if httpAddr != "" {
		handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
			return server
		}, nil)
		mux := http.NewServeMux()
		mux.Handle("/mcp", handler)
		srv := &http.Server{
			Addr:              httpAddr,
			Handler:           mux,
			ReadHeaderTimeout: 10 * time.Second,
		}
		log.Printf("izmir-mcp listening on %s (Streamable HTTP at /mcp)", httpAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
		return
	}

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintf(os.Stderr, "izmir-mcp stdio error: %v\n", err)
		os.Exit(1)
	}
}

func newMCPServer(sdk *izmir.Izmir) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "izmir-mcp",
		Version: client.Version,
	}, nil)

	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "ckan_search_packages",
		Description: "Search İzmir Open Data CKAN datasets by keyword.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in searchPackagesInput) (*mcp.CallToolResult, any, error) {
		rows := in.Rows
		if rows <= 0 {
			rows = 10
		}
		if rows > 50 {
			rows = 50
		}
		res, err := sdk.CKAN.SearchPackages(ctx, endpoints.CKANPackageSearchOptions{
			Q:     in.Query,
			Rows:  rows,
			Start: in.Start,
		})
		if err != nil {
			return nil, nil, err
		}
		return jsonTextResult(res)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "ckan_get_package",
		Description: "Get metadata and resource URLs for a single CKAN dataset.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getPackageInput) (*mcp.CallToolResult, any, error) {
		pkg, err := sdk.CKAN.GetPackage(ctx, in.ID)
		if err != nil {
			return nil, nil, err
		}
		return jsonTextResult(pkg)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "ckan_search_datastore",
		Description: "Query rows from a CKAN datastore resource.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in searchDatastoreInput) (*mcp.CallToolResult, any, error) {
		limit := in.Limit
		if limit <= 0 {
			limit = 25
		}
		if limit > 100 {
			limit = 100
		}
		res, err := sdk.CKAN.SearchDatastore(ctx, in.ResourceID, endpoints.CKANDatastoreSearchOptions{
			Q:      in.Query,
			Limit:  limit,
			Offset: in.Offset,
		})
		if err != nil {
			return nil, nil, err
		}
		return jsonTextResult(res)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "izmir_get_openapi",
		Description: "Read-only GET request to openapi.izmir.bel.tr/api/<path>.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getPathInput) (*mcp.CallToolResult, any, error) {
		res, err := client.Get[any](ctx, sdk.Client, in.Path)
		if err != nil {
			return nil, nil, err
		}
		return jsonTextResult(res)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "izmir_get_opendata",
		Description: "Read-only GET request to acikveriwapi.izmir.bel.tr/<path>.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in getPathInput) (*mcp.CallToolResult, any, error) {
		res, err := client.GetOpenData[any](ctx, sdk.Client, in.Path, nil)
		if err != nil {
			return nil, nil, err
		}
		return jsonTextResult(res)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "izmir_nobetci_eczaneler",
		Description: "List currently on-duty (nöbetçi) pharmacies in İzmir.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
		res, err := sdk.Eczaneler.GetNobetciList(ctx)
		if err != nil {
			return nil, nil, err
		}
		return jsonTextResult(res)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "izmir_yaklasan_otobusler",
		Description: "List ESHOT buses approaching a given bus stop ID.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in approachingBusesInput) (*mcp.CallToolResult, any, error) {
		res, err := sdk.Eshot.GetDuragaYaklasanOtobusList(ctx, in.DurakID)
		if err != nil {
			return nil, nil, err
		}
		return jsonTextResult(res)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "izmir_baraj_durumu",
		Description: "Fetch latest İzmir dam water volume, level, and occupancy rates.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
		res, err := sdk.Izsu.GetBarajSuDurumu(ctx, endpoints.IzsuBarajSuDurumuOptions{})
		if err != nil {
			return nil, nil, err
		}
		return jsonTextResult(res)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "izmir_otopark_doluluk",
		Description: "Fetch İzmir municipal car park capacities and live occupancy.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
		res, err := sdk.Otopark.GetList(ctx)
		if err != nil {
			return nil, nil, err
		}
		return jsonTextResult(res)
	})

	server.AddResource(&mcp.Resource{
		URI:         "izmir://catalog/summary",
		Name:        "CKAN Catalog Summary",
		Description: "Live counts of İzmir Open Data CKAN packages, organizations, and tags.",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		pkgs, err := sdk.CKAN.ListPackages(ctx, 0, 0)
		if err != nil {
			return nil, err
		}
		orgs, err := sdk.CKAN.ListOrganizations(ctx)
		if err != nil {
			return nil, err
		}
		tags, err := sdk.CKAN.ListTags(ctx, "")
		if err != nil {
			return nil, err
		}
		return jsonResourceResult(req.Params.URI, map[string]int{
			"packages":      len(pkgs),
			"organizations": len(orgs),
			"tags":          len(tags),
		})
	})

	server.AddResource(&mcp.Resource{
		URI:         "izmir://baraj/durum",
		Name:        "İzmir Dam Water Status",
		Description: "Latest dam water volume, level, and occupancy percentages from İZSU.",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		res, err := sdk.Izsu.GetBarajSuDurumu(ctx, endpoints.IzsuBarajSuDurumuOptions{})
		if err != nil {
			return nil, err
		}
		return jsonResourceResult(req.Params.URI, res)
	})

	server.AddResource(&mcp.Resource{
		URI:         "izmir://eczaneler/nobetci",
		Name:        "İzmir On-Duty Pharmacies",
		Description: "Currently on-duty (nöbetçi) pharmacies across İzmir.",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		res, err := sdk.Eczaneler.GetNobetciList(ctx)
		if err != nil {
			return nil, err
		}
		return jsonResourceResult(req.Params.URI, res)
	})

	return server
}

func jsonResourceResult(uri string, v any) (*mcp.ReadResourceResult, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{
				URI:      uri,
				MIMEType: "application/json",
				Text:     string(b),
			},
		},
	}, nil
}

func jsonTextResult(v any) (*mcp.CallToolResult, any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(b)},
		},
	}, nil, nil
}
