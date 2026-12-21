package endpoints

import (
	"context"
	"net/http"
	"testing"
)

// TestCKANModules_ResourceIDs checks that each CKAN-backed module method asks
// for its own resource and decodes the live record shape.
func TestCKANModules_ResourceIDs(t *testing.T) {
	var gotRes string
	c := newCKANTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotRes = r.URL.Query().Get("resource_id")
		var rec map[string]any
		switch gotRes {
		case TuvaletModulerResource:
			rec = map[string]any{"_id": 1, "TESIS_ADI": "Alsancak", "UCLETLI_MI": "evet", "KABIN_ADEDI": 2, "ENLEM": 38.26}
		case IzumHizVeSureResource:
			rec = map[string]any{"_id": 1, "TARIH": "2020-06-25T00:00:00", "HIZ": 39.5, "SURE": 10}
		case ItfaiyeAcilMudahaleResource:
			rec = map[string]any{"_id": 1, "YIL": 2026, "AY": 10, "KATEGORI": "YANGIN VAKALARI", "MUDAHALE_ADEDI": 1}
		default:
			rec = map[string]any{"_id": 1}
		}
		writeCKAN(w, map[string]any{"total": 1, "records": []any{rec}})
	})
	ctx := context.Background()
	opts := CKANDatastoreSearchOptions{}

	tests := []struct {
		name    string
		wantRes string
		call    func() error
	}{
		{"Izum.GetAnaArterHizVeSure", IzumHizVeSureResource, func() error {
			r, err := NewIzumEndpoint(c).GetAnaArterHizVeSure(ctx, opts)
			if err == nil && (r.Records[0].Hiz != 39.5 || r.Records[0].Sure != 10) {
				t.Errorf("HizVeSure = %+v", r.Records[0])
			}
			return err
		}},
		{"Izum.GetVmsPanolari", IzumVmsPanoResource, func() error {
			_, err := NewIzumEndpoint(c).GetVmsPanolari(ctx, opts)
			return err
		}},
		{"Izum.GetAracSayimVerileri", IzumAracSayimResource, func() error {
			_, err := NewIzumEndpoint(c).GetAracSayimVerileri(ctx, opts)
			return err
		}},
		{"Itfaiye.GetAcilMudahaleIstatistigi", ItfaiyeAcilMudahaleResource, func() error {
			r, err := NewItfaiyeEndpoint(c).GetAcilMudahaleIstatistigi(ctx, opts)
			if err == nil && (r.Records[0].Yil != 2026 || r.Records[0].Kategori != "YANGIN VAKALARI") {
				t.Errorf("AcilMudahale = %+v", r.Records[0])
			}
			return err
		}},
		{"Itfaiye.GetEgitimHizmetleri", ItfaiyeEgitimHizmetiResource, func() error {
			_, err := NewItfaiyeEndpoint(c).GetEgitimHizmetleri(ctx, opts)
			return err
		}},
		{"Tuvalet.GetAkilliTuvaletler", TuvaletAkilliResource, func() error {
			_, err := NewTuvaletEndpoint(c).GetAkilliTuvaletler(ctx, opts)
			return err
		}},
		{"Tuvalet.GetModulerTuvaletler", TuvaletModulerResource, func() error {
			r, err := NewTuvaletEndpoint(c).GetModulerTuvaletler(ctx, opts)
			if err == nil && (r.Records[0].UcretliMi != "evet" || r.Records[0].KabinAdedi != 2) {
				t.Errorf("ModulerTuvalet = %+v", r.Records[0])
			}
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); err != nil {
				t.Fatal(err)
			}
			if gotRes != tt.wantRes {
				t.Errorf("resource_id = %q, want %q", gotRes, tt.wantRes)
			}
		})
	}
}
