package endpoints

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// TestTramvayEndpoint_GetSeferSiklikList_FractionalAralik uses the shape of
// GET tramvay/seferler/1 as recorded on 2026-12-21, where Aralik is 7.5.
func TestTramvayEndpoint_GetSeferSiklikList_FractionalAralik(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tramvay/seferler/1" {
			t.Errorf("path = %q, want /tramvay/seferler/1", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[
			{"Sira":1,"BaslangicSaati":"06:00:00","TarifeId":1,"BitisSaati":"06:30:00","Aralik":7.5,"SeferId":1},
			{"Sira":2,"BaslangicSaati":"06:30:00","TarifeId":1,"BitisSaati":"09:00:00","Aralik":5,"SeferId":1}
		]`))
	}))
	defer srv.Close()

	c := client.NewClient(client.WithHTTPClient(srv.Client()))
	c.BaseURL = srv.URL + "/"

	res, err := NewTramvayEndpoint(c).GetSeferSiklikList(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetSeferSiklikList: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("len = %d, want 2", len(res))
	}
	if res[0].Aralik != 7.5 || res[1].Aralik != 5 {
		t.Errorf("Aralik = %v, %v, want 7.5, 5", res[0].Aralik, res[1].Aralik)
	}
	if res[0].Sira != 1 || res[0].BaslangicSaati != "06:00:00" || res[0].SeferId != 1 {
		t.Errorf("first band = %+v", res[0])
	}
}
