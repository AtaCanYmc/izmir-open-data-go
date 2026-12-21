package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	izmir "github.com/AtaCanYmc/izmir-open-data-go"
	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/cmd/internal/output"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
	"github.com/spf13/cobra"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	var (
		formatStr  string
		whereExpr  string
		selectCols string
		timeout    time.Duration
		maxBytes   int64
	)

	root := &cobra.Command{
		Use:   "izmir",
		Short: "İzmir Büyükşehir Belediyesi Açık Veri CLI",
	}
	root.PersistentFlags().StringVarP(&formatStr, "format", "f", "table", "Output format: table, json, ndjson, csv, markdown, geojson")
	root.PersistentFlags().StringVar(&whereExpr, "where", "", "Filter rows by exact key=value match")
	root.PersistentFlags().StringVar(&selectCols, "select", "", "Comma-separated list of fields to keep")
	root.PersistentFlags().DurationVar(&timeout, "timeout", 30*time.Second, "Request timeout")
	root.PersistentFlags().Int64Var(&maxBytes, "max-bytes", 10<<20, "Maximum response size in bytes")

	writeOut := func(cmd *cobra.Command, f output.Format, v any) error {
		filtered, err := output.FilterAndProject(v, whereExpr, selectCols)
		if err != nil {
			return err
		}
		return output.Write(cmd.OutOrStdout(), f, filtered)
	}

	newSDK := func() (*izmir.Izmir, output.Format, error) {
		f, err := output.ParseFormat(formatStr)
		if err != nil {
			return nil, "", err
		}
		sdk := izmir.New(
			client.WithHTTPClient(&http.Client{Timeout: timeout}),
			client.WithMaxResponseBytes(maxBytes),
		)
		return sdk, f, nil
	}

	var useOpenData bool
	getCmd := &cobra.Command{
		Use:   "get <path>",
		Short: "Fetch JSON from OpenAPI (default) or Open Data API (--opendata)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sdk, f, err := newSDK()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			var res any
			if useOpenData {
				res, err = client.GetOpenData[any](ctx, sdk.Client, args[0], nil)
			} else {
				res, err = client.Get[any](ctx, sdk.Client, args[0])
			}
			if err != nil {
				return err
			}
			return writeOut(cmd, f, res)
		},
	}
	getCmd.Flags().BoolVar(&useOpenData, "opendata", false, "Query acikveriwapi.izmir.bel.tr instead of openapi.izmir.bel.tr/api")

	var searchRows, searchStart int
	searchCmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search CKAN datasets",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sdk, f, err := newSDK()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			res, err := sdk.CKAN.SearchPackages(ctx, endpoints.CKANPackageSearchOptions{
				Q:     args[0],
				Rows:  searchRows,
				Start: searchStart,
			})
			if err != nil {
				return err
			}
			type row struct {
				Name      string `json:"name"`
				Title     string `json:"title"`
				Resources int    `json:"resources"`
			}
			rows := make([]row, len(res.Results))
			for i, p := range res.Results {
				rows[i] = row{Name: p.Name, Title: p.Title, Resources: len(p.Resources)}
			}
			return writeOut(cmd, f, rows)
		},
	}
	searchCmd.Flags().IntVar(&searchRows, "rows", 20, "Number of results")
	searchCmd.Flags().IntVar(&searchStart, "start", 0, "Offset")

	inspectCmd := &cobra.Command{
		Use:   "inspect <package-id>",
		Short: "Inspect a CKAN dataset and its resources",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sdk, f, err := newSDK()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			pkg, err := sdk.CKAN.GetPackage(ctx, args[0])
			if err != nil {
				return err
			}
			return writeOut(cmd, f, pkg)
		},
	}

	var dsQuery string
	var dsLimit, dsOffset int
	datastoreCmd := &cobra.Command{
		Use:   "datastore <resource-id>",
		Short: "Query a CKAN datastore resource",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sdk, f, err := newSDK()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			res, err := sdk.CKAN.SearchDatastore(ctx, args[0], endpoints.CKANDatastoreSearchOptions{
				Q:      dsQuery,
				Limit:  dsLimit,
				Offset: dsOffset,
			})
			if err != nil {
				return err
			}
			return writeOut(cmd, f, res.Records)
		},
	}
	datastoreCmd.Flags().StringVar(&dsQuery, "q", "", "Full-text filter")
	datastoreCmd.Flags().IntVar(&dsLimit, "limit", 50, "Maximum rows")
	datastoreCmd.Flags().IntVar(&dsOffset, "offset", 0, "Row offset")

	statsCmd := &cobra.Command{
		Use:   "stats",
		Short: "Show CKAN catalog summary counts",
		RunE: func(cmd *cobra.Command, args []string) error {
			sdk, f, err := newSDK()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			pkgs, err := sdk.CKAN.ListPackages(ctx, 0, 0)
			if err != nil {
				return err
			}
			orgs, err := sdk.CKAN.ListOrganizations(ctx)
			if err != nil {
				return err
			}
			tags, err := sdk.CKAN.ListTags(ctx, "")
			if err != nil {
				return err
			}
			return writeOut(cmd, f, map[string]int{
				"packages":      len(pkgs),
				"organizations": len(orgs),
				"tags":          len(tags),
			})
		},
	}

	healthCmd := &cobra.Command{
		Use:   "health",
		Short: "Check İzmir Open Data API backends",
		RunE: func(cmd *cobra.Command, args []string) error {
			sdk, f, err := newSDK()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			type check struct {
				Backend string `json:"backend"`
				Status  string `json:"status"`
				Latency string `json:"latency"`
				Error   string `json:"error,omitempty"`
			}
			run := func(name string, fn func() error) check {
				start := time.Now()
				err := fn()
				c := check{Backend: name, Status: "ok", Latency: time.Since(start).Round(time.Millisecond).String()}
				if err != nil {
					c.Status = "error"
					c.Error = err.Error()
				}
				return c
			}
			results := []check{
				run("openapi", func() error {
					_, err := sdk.Izsu.GetSubeList(ctx)
					return err
				}),
				run("opendata", func() error {
					_, err := sdk.Izsu.GetBarajTesisleri(ctx)
					return err
				}),
				run("ckan", func() error {
					_, err := sdk.CKAN.SearchPackages(ctx, endpoints.CKANPackageSearchOptions{Rows: 1})
					return err
				}),
			}
			return writeOut(cmd, f, results)
		},
	}

	var browseLimit int
	var browseOrg string
	browseCmd := &cobra.Command{
		Use:   "browse",
		Short: "Browse CKAN datasets, optionally filtered by organization",
		RunE: func(cmd *cobra.Command, args []string) error {
			sdk, f, err := newSDK()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			fq := ""
			if browseOrg != "" {
				fq = "organization:" + browseOrg
			}
			res, err := sdk.CKAN.SearchPackages(ctx, endpoints.CKANPackageSearchOptions{
				FQ:   fq,
				Rows: browseLimit,
				Sort: "metadata_modified desc",
			})
			if err != nil {
				return err
			}
			type row struct {
				Name      string `json:"name"`
				Title     string `json:"title"`
				Resources int    `json:"resources"`
			}
			rows := make([]row, len(res.Results))
			for i, p := range res.Results {
				rows[i] = row{Name: p.Name, Title: p.Title, Resources: len(p.Resources)}
			}
			return writeOut(cmd, f, rows)
		},
	}
	browseCmd.Flags().IntVar(&browseLimit, "limit", 25, "Maximum datasets to list")
	browseCmd.Flags().StringVar(&browseOrg, "org", "", "Filter by CKAN organization slug")

	root.AddCommand(getCmd, searchCmd, browseCmd, inspectCmd, datastoreCmd, statsCmd, healthCmd)
	return root
}
