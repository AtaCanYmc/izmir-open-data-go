package endpoints

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"strconv"
	"strings"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// CKANTag is a tag attached to a CKAN package.
type CKANTag struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
}

// CKANOrganization is the publisher of a CKAN package.
type CKANOrganization struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
}

// CKANResource is one file or table of a CKAN package.
type CKANResource struct {
	ID              string  `json:"id"`
	PackageID       string  `json:"package_id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Format          string  `json:"format"`
	URL             string  `json:"url"`
	DatastoreActive bool    `json:"datastore_active"`
	Size            *int64  `json:"size"`
	Mimetype        *string `json:"mimetype"`
	State           string  `json:"state"`
	Position        int     `json:"position"`
	URLType         *string `json:"url_type"`
	Created         string  `json:"created"`
	LastModified    string  `json:"last_modified"`
}

// CKANPackage is a dataset on the İzmir Open Data portal.
type CKANPackage struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Title            string            `json:"title"`
	Notes            string            `json:"notes"`
	Author           string            `json:"author"`
	AuthorEmail      *string           `json:"author_email"`
	Maintainer       string            `json:"maintainer"`
	MaintainerEmail  *string           `json:"maintainer_email"`
	NumResources     int               `json:"num_resources"`
	NumTags          int               `json:"num_tags"`
	Resources        []CKANResource    `json:"resources"`
	Tags             []CKANTag         `json:"tags"`
	Organization     *CKANOrganization `json:"organization"`
	MetadataCreated  string            `json:"metadata_created"`
	MetadataModified string            `json:"metadata_modified"`
	LicenseID        string            `json:"license_id"`
	LicenseTitle     string            `json:"license_title"`
	LicenseURL       *string           `json:"license_url"`
	State            string            `json:"state"`
	Type             string            `json:"type"`
	URL              *string           `json:"url"`
	Version          *string           `json:"version"`
	IsOpen           bool              `json:"isopen"`
	Private          bool              `json:"private"`
}

// CKANPackageSearchResult is the result of SearchPackages.
type CKANPackageSearchResult struct {
	Count   int           `json:"count"`
	Results []CKANPackage `json:"results"`
}

// CKANPackageSearchOptions filters SearchPackages. Zero values are not sent.
type CKANPackageSearchOptions struct {
	// Q is a free-text query, such as "otopark".
	Q string
	// FQ is a filter query, such as "tags:ulasim" or "res_format:CSV".
	FQ string
	// Rows is the page size; the portal default is 10.
	Rows int
	// Start is the offset of the first result.
	Start int
	// Sort is a sort rule, such as "metadata_modified desc".
	Sort string
}

// CKANDatastoreField describes one column of a datastore table.
type CKANDatastoreField struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Info *struct {
		Notes string `json:"notes"`
		Label string `json:"label"`
	} `json:"info,omitempty"`
}

// CKANDatastoreSearchResult is one page of datastore_search records.
type CKANDatastoreSearchResult[T any] struct {
	ResourceID string               `json:"resource_id"`
	Fields     []CKANDatastoreField `json:"fields"`
	Records    []T                  `json:"records"`
	Limit      int                  `json:"limit"`
	Offset     int                  `json:"offset"`
	Total      int                  `json:"total"`
}

// CKANDatastoreSearchOptions filters a datastore search. Zero values are not sent.
type CKANDatastoreSearchOptions struct {
	// Q is a full-text query across all columns.
	Q string
	// Filters matches columns exactly, such as {"ILCE": "KONAK"}.
	Filters map[string]any
	// Limit is the page size; the portal default is 100.
	Limit  int
	Offset int
	// Sort is a sort rule, such as "_id desc".
	Sort string
	// Fields limits the returned columns.
	Fields []string
}

// CKANDatastoreDump is a whole datastore table. Each record is a row of
// values in the order of Fields.
type CKANDatastoreDump struct {
	Fields  []CKANDatastoreField `json:"fields"`
	Records [][]any              `json:"records"`
}

// CKANEndpoint contains catalog and datastore methods of the CKAN API at
// acikveri.bizizmir.com.
type CKANEndpoint struct {
	Client *client.Client
}

// NewCKANEndpoint creates a new CKANEndpoint.
func NewCKANEndpoint(client *client.Client) *CKANEndpoint {
	return &CKANEndpoint{Client: client}
}

// ListPackages returns the names of all datasets. limit and offset are
// ignored when zero.
func (e *CKANEndpoint) ListPackages(ctx context.Context, limit, offset int) ([]string, error) {
	if limit < 0 || offset < 0 {
		return nil, fmt.Errorf("ckan: limit and offset must not be negative")
	}
	params := map[string]string{}
	setInt(params, "limit", limit)
	setInt(params, "offset", offset)
	return client.GetCKAN[[]string](ctx, e.Client, "package_list", params)
}

// SearchPackages searches the dataset catalog.
func (e *CKANEndpoint) SearchPackages(ctx context.Context, opts CKANPackageSearchOptions) (*CKANPackageSearchResult, error) {
	if opts.Rows < 0 || opts.Start < 0 {
		return nil, fmt.Errorf("ckan: rows and start must not be negative")
	}
	params := map[string]string{}
	setStr(params, "q", opts.Q)
	setStr(params, "fq", opts.FQ)
	setInt(params, "rows", opts.Rows)
	setInt(params, "start", opts.Start)
	setStr(params, "sort", opts.Sort)
	return client.GetCKAN[*CKANPackageSearchResult](ctx, e.Client, "package_search", params)
}

// GetPackage returns a dataset by name or ID, with its resources.
func (e *CKANEndpoint) GetPackage(ctx context.Context, idOrName string) (*CKANPackage, error) {
	return client.GetCKAN[*CKANPackage](ctx, e.Client, "package_show", map[string]string{"id": idOrName})
}

// ListOrganizations returns the names of the publishing organizations.
func (e *CKANEndpoint) ListOrganizations(ctx context.Context) ([]string, error) {
	return client.GetCKAN[[]string](ctx, e.Client, "organization_list", nil)
}

// ListGroups returns the names of the dataset groups.
func (e *CKANEndpoint) ListGroups(ctx context.Context) ([]string, error) {
	return client.GetCKAN[[]string](ctx, e.Client, "group_list", nil)
}

// ListTags returns all tags, or those containing query when it is not empty.
func (e *CKANEndpoint) ListTags(ctx context.Context, query string) ([]string, error) {
	params := map[string]string{}
	setStr(params, "query", query)
	return client.GetCKAN[[]string](ctx, e.Client, "tag_list", params)
}

// SearchDatastore returns one page of records from a datastore resource as
// maps. Use SearchDatastore (the package function) to decode into a struct.
func (e *CKANEndpoint) SearchDatastore(ctx context.Context, resourceID string, opts CKANDatastoreSearchOptions) (*CKANDatastoreSearchResult[map[string]any], error) {
	return SearchDatastore[map[string]any](ctx, e.Client, resourceID, opts)
}

// DumpDatastore returns a whole datastore table in one request.
func (e *CKANEndpoint) DumpDatastore(ctx context.Context, resourceID string) (*CKANDatastoreDump, error) {
	return client.GetCKANDump[*CKANDatastoreDump](ctx, e.Client, resourceID)
}

// SearchDatastore returns one page of records from a datastore resource,
// decoded into T.
func SearchDatastore[T any](ctx context.Context, c *client.Client, resourceID string, opts CKANDatastoreSearchOptions) (*CKANDatastoreSearchResult[T], error) {
	if strings.TrimSpace(resourceID) == "" {
		return nil, fmt.Errorf("ckan: empty resource ID")
	}
	if opts.Limit < 0 || opts.Offset < 0 {
		return nil, fmt.Errorf("ckan: limit and offset must not be negative")
	}
	params := map[string]string{"resource_id": resourceID}
	setStr(params, "q", opts.Q)
	if len(opts.Filters) > 0 {
		b, err := json.Marshal(opts.Filters)
		if err != nil {
			return nil, fmt.Errorf("ckan: encode filters: %w", err)
		}
		params["filters"] = string(b)
	}
	setInt(params, "limit", opts.Limit)
	setInt(params, "offset", opts.Offset)
	setStr(params, "sort", opts.Sort)
	setStr(params, "fields", strings.Join(opts.Fields, ","))
	// Track metadata presence separately from its zero value, without changing
	// the public result type or decoding the records twice.
	type pageResponse struct {
		CKANDatastoreSearchResult[T]
		Total  *int `json:"total"`
		Offset *int `json:"offset"`
		Limit  *int `json:"limit"`
	}
	page, err := client.GetCKAN[*pageResponse](ctx, c, "datastore_search", params)
	if err != nil {
		return nil, err
	}
	if page == nil {
		return nil, fmt.Errorf("ckan: null datastore result")
	}
	if page.Total == nil || *page.Total < 0 {
		return nil, fmt.Errorf("ckan: missing or invalid datastore total")
	}
	if page.Offset != nil && *page.Offset != opts.Offset {
		return nil, fmt.Errorf("ckan: unexpected datastore offset %d, want %d", *page.Offset, opts.Offset)
	}
	result := &page.CKANDatastoreSearchResult
	result.Total = *page.Total
	result.Offset = opts.Offset
	n := len(result.Records)
	if page.Limit != nil {
		if *page.Limit < 0 || n > *page.Limit {
			return nil, fmt.Errorf("ckan: invalid datastore limit %d for %d records", *page.Limit, n)
		}
		result.Limit = *page.Limit
	}
	if opts.Limit > 0 && n > opts.Limit {
		return nil, fmt.Errorf("ckan: datastore returned %d records, exceeding requested limit %d", n, opts.Limit)
	}
	if n > 0 && n > result.Total-opts.Offset {
		return nil, fmt.Errorf("ckan: datastore records exceed reported total %d at offset %d", result.Total, opts.Offset)
	}
	return result, nil
}

// AllDatastoreRecords iterates over every record of a datastore resource,
// fetching pages of opts.Limit records (100 when zero) starting at
// opts.Offset. Iteration stops after the last page, when the caller breaks
// out, or after yielding the first error. Sorting defaults to _id asc and
// appends _id asc to a caller's sort as a unique tie-breaker. This provides
// deterministic order for an unchanged table, but not snapshot isolation.
func AllDatastoreRecords[T any](ctx context.Context, c *client.Client, resourceID string, opts CKANDatastoreSearchOptions) iter.Seq2[T, error] {
	if opts.Limit == 0 {
		opts.Limit = 100
	}
	if strings.TrimSpace(opts.Sort) == "" {
		opts.Sort = "_id asc"
	} else {
		opts.Sort += ", _id asc"
	}
	return func(yield func(T, error) bool) {
		opts := opts
		var zero T
		for {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}
			page, err := SearchDatastore[T](ctx, c, resourceID, opts)
			if ctxErr := ctx.Err(); ctxErr != nil {
				yield(zero, ctxErr)
				return
			}
			if err != nil {
				yield(zero, err)
				return
			}
			if len(page.Records) == 0 && opts.Offset < page.Total {
				yield(zero, fmt.Errorf("ckan: empty page at offset %d before total %d", opts.Offset, page.Total))
				return
			}
			for _, r := range page.Records {
				if err := ctx.Err(); err != nil {
					yield(zero, err)
					return
				}
				if !yield(r, nil) {
					return
				}
			}
			opts.Offset += len(page.Records)
			if len(page.Records) == 0 || opts.Offset >= page.Total {
				return
			}
		}
	}
}

func setStr(params map[string]string, key, v string) {
	if v != "" {
		params[key] = v
	}
}

func setInt(params map[string]string, key string, v int) {
	if v != 0 {
		params[key] = strconv.Itoa(v)
	}
}
