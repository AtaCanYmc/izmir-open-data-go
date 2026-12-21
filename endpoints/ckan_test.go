package endpoints

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

func newCKANTestClient(t *testing.T, h http.HandlerFunc) *client.Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := client.NewClient(client.WithHTTPClient(srv.Client()))
	c.CKANBaseURL = srv.URL + "/api/3/action/"
	c.CKANDumpBaseURL = srv.URL + "/datastore/dump/"
	return c
}

func writeCKAN(w http.ResponseWriter, result any) {
	b, _ := json.Marshal(map[string]any{"success": true, "result": result})
	w.Write(b)
}

type tuvaletRow struct {
	ID   int    `json:"_id"`
	Ilce string `json:"ILCE"`
}

func TestSearchDatastore_Params(t *testing.T) {
	c := newCKANTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/3/action/datastore_search" {
			t.Errorf("path = %q", r.URL.Path)
		}
		q := r.URL.Query()
		want := map[string]string{
			"resource_id": "res-1",
			"q":           "wc",
			"filters":     `{"ILCE":"KONAK"}`,
			"limit":       "2",
			"sort":        "_id desc",
			"fields":      "_id,ILCE",
		}
		for k, v := range want {
			if q.Get(k) != v {
				t.Errorf("%s = %q, want %q", k, q.Get(k), v)
			}
		}
		if q.Has("offset") {
			t.Errorf("offset sent for zero value")
		}
		writeCKAN(w, map[string]any{"resource_id": "res-1", "total": 13, "limit": 2,
			"records": []map[string]any{{"_id": 1, "ILCE": "KONAK"}}})
	})

	res, err := SearchDatastore[tuvaletRow](context.Background(), c, "res-1", CKANDatastoreSearchOptions{
		Q: "wc", Filters: map[string]any{"ILCE": "KONAK"}, Limit: 2, Sort: "_id desc", Fields: []string{"_id", "ILCE"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 13 || len(res.Records) != 1 || res.Records[0] != (tuvaletRow{1, "KONAK"}) {
		t.Errorf("got %+v", res)
	}

	if _, err := SearchDatastore[tuvaletRow](context.Background(), c, " ", CKANDatastoreSearchOptions{}); err == nil {
		t.Error("empty resource ID: want error")
	}
}

func TestAllDatastoreRecords(t *testing.T) {
	const total = 5
	var offsets []string
	c := newCKANTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		offsets = append(offsets, q.Get("offset"))
		off, _ := strconv.Atoi(q.Get("offset"))
		lim, _ := strconv.Atoi(q.Get("limit"))
		var recs []map[string]any
		for i := off; i < off+lim && i < total; i++ {
			recs = append(recs, map[string]any{"_id": i + 1})
		}
		writeCKAN(w, map[string]any{"total": total, "records": recs})
	})

	var ids []int
	for r, err := range AllDatastoreRecords[tuvaletRow](context.Background(), c, "res", CKANDatastoreSearchOptions{Limit: 2}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, r.ID)
	}
	if len(ids) != total || ids[0] != 1 || ids[4] != 5 {
		t.Errorf("ids = %v", ids)
	}
	if len(offsets) != 3 || offsets[0] != "" || offsets[1] != "2" || offsets[2] != "4" {
		t.Errorf("offsets = %q, want 3 pages", offsets)
	}

	offsets = nil
	for r := range AllDatastoreRecords[tuvaletRow](context.Background(), c, "res", CKANDatastoreSearchOptions{Limit: 2}) {
		if r.ID == 3 {
			break
		}
	}
	if len(offsets) != 2 {
		t.Errorf("early break fetched %d pages, want 2", len(offsets))
	}
}

func TestAllDatastoreRecords_Error(t *testing.T) {
	c := newCKANTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"success":false,"error":{"message":"Not found: Resource was not found."}}`))
	})
	n := 0
	for _, err := range AllDatastoreRecords[tuvaletRow](context.Background(), c, "missing", CKANDatastoreSearchOptions{}) {
		n++
		var ckanErr *core.CKANError
		if !errors.As(err, &ckanErr) {
			t.Errorf("err = %v, want *core.CKANError", err)
		}
	}
	if n != 1 {
		t.Errorf("yielded %d times, want 1", n)
	}
}

func TestSearchDatastore_InvalidPage(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"null result", `null`},
		{"missing total", `{"records":[{"_id":1}]}`},
		{"null total", `{"total":null,"records":[]}`},
		{"negative total", `{"total":-1,"records":[]}`},
		{"wrong offset", `{"total":3,"offset":0,"records":[{"_id":1}]}`},
		{"invalid limit", `{"total":3,"offset":1,"limit":-1,"records":[]}`},
		{"too many records", `{"total":3,"offset":1,"limit":1,"records":[{"_id":2},{"_id":3}]}`},
		{"records past total", `{"total":1,"offset":1,"records":[{"_id":2}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newCKANTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Write([]byte(`{"success":true,"result":` + tt.body + `}`))
			})
			page, err := SearchDatastore[tuvaletRow](context.Background(), c, "res", CKANDatastoreSearchOptions{Offset: 1, Limit: 1})
			if page != nil || err == nil {
				t.Errorf("page = %+v, error = %v; want invalid response error", page, err)
			}
			n := 0
			for _, err := range AllDatastoreRecords[tuvaletRow](context.Background(), c, "res", CKANDatastoreSearchOptions{Offset: 1, Limit: 1}) {
				n++
				if err == nil {
					t.Error("invalid page yielded a record")
					break
				}
			}
			if n != 1 {
				t.Errorf("yielded %d times, want one error", n)
			}
		})
	}
}

func TestCKAN_InvalidPaginationOptions(t *testing.T) {
	c := newCKANTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("invalid pagination made an HTTP request")
		w.WriteHeader(http.StatusBadRequest)
	})
	ctx := context.Background()
	e := NewCKANEndpoint(c)
	for _, opts := range []CKANDatastoreSearchOptions{{Offset: -1}, {Limit: -1}} {
		if _, err := SearchDatastore[tuvaletRow](ctx, c, "res", opts); err == nil {
			t.Errorf("SearchDatastore(%+v) succeeded", opts)
		}
		n := 0
		for _, err := range AllDatastoreRecords[tuvaletRow](ctx, c, "res", opts) {
			n++
			if err == nil {
				t.Error("iterator succeeded with invalid options")
			}
		}
		if n != 1 {
			t.Errorf("yielded %d times, want one error", n)
		}
	}
	for _, pair := range [][2]int{{-1, 0}, {0, -1}} {
		if _, err := e.ListPackages(ctx, pair[0], pair[1]); err == nil {
			t.Error("ListPackages accepted negative pagination")
		}
		if _, err := e.SearchPackages(ctx, CKANPackageSearchOptions{Rows: pair[0], Start: pair[1]}); err == nil {
			t.Error("SearchPackages accepted negative pagination")
		}
	}
}

func TestAllDatastoreRecords_Cancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := newCKANTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeCKAN(w, map[string]any{"total": 3, "records": []tuvaletRow{{ID: 1}, {ID: 2}, {ID: 3}}})
	})
	var count, errs int
	for _, err := range AllDatastoreRecords[tuvaletRow](ctx, c, "res", CKANDatastoreSearchOptions{}) {
		if err != nil {
			errs++
			if !errors.Is(err, context.Canceled) {
				t.Errorf("error = %v, want context.Canceled", err)
			}
			continue
		}
		count++
		cancel()
	}
	if count != 1 || errs != 1 {
		t.Errorf("records=%d errors=%d, want 1 each", count, errs)
	}
}

func TestAllDatastoreRecords_AlreadyCancelled(t *testing.T) {
	c := newCKANTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("cancelled iterator made an HTTP request")
		w.WriteHeader(http.StatusBadRequest)
	})
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	expired, stop := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stop()
	for _, ctx := range []context.Context{cancelled, expired} {
		n := 0
		for _, err := range AllDatastoreRecords[tuvaletRow](ctx, c, "res", CKANDatastoreSearchOptions{}) {
			n++
			if !errors.Is(err, ctx.Err()) {
				t.Errorf("error = %v, want %v", err, ctx.Err())
			}
		}
		if n != 1 {
			t.Errorf("yielded %d times, want one error", n)
		}
	}
}

func TestAllDatastoreRecords_SortAndReuse(t *testing.T) {
	for _, sort := range []string{"", "ILCE desc", "_id desc"} {
		t.Run(sort, func(t *testing.T) {
			wantSort := "_id asc"
			if sort != "" {
				wantSort = sort + ", _id asc"
			}
			c := newCKANTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if q.Get("sort") != wantSort || q.Get("fields") != "ILCE" {
					t.Errorf("query = %s, want sort %q and fields ILCE", q, wantSort)
				}
				offset, _ := strconv.Atoi(q.Get("offset"))
				writeCKAN(w, map[string]any{"total": 3, "offset": offset, "limit": 1, "records": []tuvaletRow{{ID: offset + 1}}})
			})
			seq := AllDatastoreRecords[tuvaletRow](context.Background(), c, "res", CKANDatastoreSearchOptions{Offset: 1, Limit: 2, Sort: sort, Fields: []string{"ILCE"}})
			for range 2 {
				var ids []int
				for record, err := range seq {
					if err != nil {
						t.Fatal(err)
					}
					ids = append(ids, record.ID)
				}
				if len(ids) != 2 || ids[0] != 2 || ids[1] != 3 {
					t.Errorf("records = %v, want [2 3]", ids)
				}
			}
		})
	}
}

func TestAllDatastoreRecords_EmptyPage(t *testing.T) {
	for _, tt := range []struct{ total, offset int }{{0, 0}, {2, 3}, {2, 1}} {
		c := newCKANTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeCKAN(w, map[string]any{"total": tt.total, "offset": tt.offset, "records": []tuvaletRow{}})
		})
		n := 0
		for _, err := range AllDatastoreRecords[tuvaletRow](context.Background(), c, "res", CKANDatastoreSearchOptions{Offset: tt.offset}) {
			n++
			if err == nil || !strings.Contains(err.Error(), "empty page") {
				t.Errorf("error = %v, want empty page error", err)
			}
		}
		if tt.offset < tt.total && n != 1 || tt.offset >= tt.total && n != 0 {
			t.Errorf("total %d, offset %d: yielded %d times", tt.total, tt.offset, n)
		}
	}
}

func TestCKANEndpoint_CatalogAndDump(t *testing.T) {
	c := newCKANTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch r.URL.EscapedPath() {
		case "/api/3/action/package_search":
			if q.Get("q") != "tuvalet" || q.Get("rows") != "1" {
				t.Errorf("package_search query = %q", r.URL.RawQuery)
			}
			writeCKAN(w, map[string]any{"count": 2, "results": []map[string]any{{"name": "akilli-tuvaletler", "num_resources": 1}}})
		case "/api/3/action/package_show":
			writeCKAN(w, map[string]any{"name": q.Get("id"), "resources": []map[string]any{{"id": "r1", "datastore_active": true}}})
		case "/api/3/action/tag_list":
			writeCKAN(w, []string{"ulasim"})
		case "/datastore/dump/r%2F1":
			if q.Get("format") != "json" {
				t.Errorf("dump format = %q", q.Get("format"))
			}
			w.Write([]byte(`{"fields":[{"id":"_id","type":"int"}],"records":[[1],[2]]}`))
		default:
			t.Errorf("unexpected %s", r.URL.EscapedPath())
			http.NotFound(w, r)
		}
	})
	e := NewCKANEndpoint(c)
	ctx := context.Background()

	s, err := e.SearchPackages(ctx, CKANPackageSearchOptions{Q: "tuvalet", Rows: 1})
	if err != nil || s.Count != 2 || s.Results[0].Name != "akilli-tuvaletler" {
		t.Errorf("SearchPackages = %+v, %v", s, err)
	}
	p, err := e.GetPackage(ctx, "akilli-tuvaletler")
	if err != nil || p.Name != "akilli-tuvaletler" || !p.Resources[0].DatastoreActive {
		t.Errorf("GetPackage = %+v, %v", p, err)
	}
	tags, err := e.ListTags(ctx, "")
	if err != nil || len(tags) != 1 {
		t.Errorf("ListTags = %v, %v", tags, err)
	}
	d, err := e.DumpDatastore(ctx, "r/1")
	if err != nil || len(d.Records) != 2 || d.Fields[0].ID != "_id" {
		t.Errorf("DumpDatastore = %+v, %v", d, err)
	}
}
