package endpoints

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// csvTransport serves fixed CSV bodies by URL, since CSV sources are
// absolute URLs that BaseURL cannot redirect.
type csvTransport map[string]string

func (m csvTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := m[r.URL.String()]
	status := http.StatusOK
	if !ok {
		status, body = http.StatusNotFound, "not found"
	}
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
}

func csvClient(m csvTransport) *client.Client {
	return client.NewClient(client.WithHTTPClient(&http.Client{Transport: m}))
}

func TestEshotCSVMethods(t *testing.T) {
	c := csvClient(csvTransport{
		eshotHareketSaatleriCSV: "HAT_NO;TARIFE_ID;GIDIS_SAATI;DONUS_SAATI;SIRA;GIDIS_ENGELLI_DESTEGI;DONUS_ENGELLI_DESTEGI;BISIKLETLI_GIDIS;BISIKLETLI_DONUS;GIDIS_ELEKTRIKLI_OTOBUS;DONUS_ELEKTRIKLI_OTOBUS\n5;3;06:00;06:45;1;True;True;True;False;False;False\n",
		eshotDuraklarCSV:        "DURAK_ID;DURAK_ADI;ENLEM;BOYLAM;DURAKTAN_GECEN_HATLAR\n10007;Bahribaba;38.415144105211;27.12772009127190;29-30\n",
		eshotHatGuzergahCSV:     "HAT_NO;YON;BOYLAM;ENLEM\n5;2;26.99;38.3921\n",
		eshotBaglantiHatCSV:     "BAGLANTI_TIP_ID;HAT_NO;HAT_ADI;GUZERGAH_ACIKLAMA;ACIKLAMA;HAT_BASLANGIC;HAT_BITIS;GIDIS_CALISMA_SAATI;DONUS_CALISMA_SAATI\n1;5;NARLIDERE - ÜÇKUYULAR İSKELE;MİTHAT PAŞA CAD.;;NARLIDERE;ÜÇKUYULAR İSKELE;06:00 - 23:00;06:45 - 23:40\n",
	})
	e := NewEshotEndpoint(c)
	ctx := context.Background()

	hs, err := e.GetHareketSaatleri(ctx)
	if err != nil || len(hs) != 1 || hs[0] != (EshotHareketSaati{HatNo: 5, TarifeID: 3, GidisSaati: "06:00", DonusSaati: "06:45", Sira: 1,
		GidisEngelliDestegi: true, DonusEngelliDestegi: true, BisikletliGidis: true}) {
		t.Errorf("GetHareketSaatleri = %+v, %v", hs, err)
	}
	d, err := e.GetDuraklar(ctx)
	if err != nil || len(d) != 1 || d[0].DurakID != 10007 || d[0].Boylam != 27.1277200912719 || d[0].DuraktanGecenHatlar != "29-30" {
		t.Errorf("GetDuraklar = %+v, %v", d, err)
	}
	g, err := e.GetHatGuzergahlari(ctx)
	if err != nil || len(g) != 1 || g[0] != (EshotHatGuzergah{HatNo: 5, Yon: 2, Boylam: 26.99, Enlem: 38.3921}) {
		t.Errorf("GetHatGuzergahlari = %+v, %v", g, err)
	}
	b, err := e.GetBaglantiHatlari(ctx)
	if err != nil || len(b) != 1 || b[0].BaglantiTipID != 1 || b[0].GidisCalismaSaati != "06:00 - 23:00" || b[0].Aciklama != "" {
		t.Errorf("GetBaglantiHatlari = %+v, %v", b, err)
	}
}

func TestEshotCSV_ParseErrorReported(t *testing.T) {
	c := csvClient(csvTransport{
		eshotHatGuzergahCSV:     "HAT_NO;YON;BOYLAM;ENLEM\n5;1;26.99;38.39\n6;1;x;38.39\n",
		eshotHareketSaatleriCSV: "HAT_NO;TARIFE_ID;GIDIS_SAATI;DONUS_SAATI;SIRA;GIDIS_ENGELLI_DESTEGI;DONUS_ENGELLI_DESTEGI;BISIKLETLI_GIDIS;BISIKLETLI_DONUS;GIDIS_ELEKTRIKLI_OTOBUS;DONUS_ELEKTRIKLI_OTOBUS\n5;3;06:00;06:45;1;Evet;True;True;True;False;False\n",
	})
	e := NewEshotEndpoint(c)
	_, err := e.GetHatGuzergahlari(context.Background())
	if err == nil || !strings.Contains(err.Error(), `row 2: column BOYLAM: invalid value "x"`) {
		t.Errorf("float error = %v", err)
	}
	_, err = e.GetHareketSaatleri(context.Background())
	if err == nil || !strings.Contains(err.Error(), "GIDIS_ENGELLI_DESTEGI") {
		t.Errorf("bool error = %v", err)
	}
}

func TestTypedJSONMethods(t *testing.T) {
	tests := []struct {
		name, wantPath, body string
		call                 func(ctx context.Context, c *client.Client) error
	}{
		{"Metro.GetSeferSaatleri", "/metro/sefersaatleri", `[{"Sira":1,"Aralik":7.5,"TarifeId":1,"SeferId":1069}]`,
			func(ctx context.Context, c *client.Client) error {
				r, err := NewMetroEndpoint(c).GetSeferSaatleri(ctx)
				if err == nil && (r[0].Aralik != 7.5 || r[0].SeferID != 1069) {
					t.Errorf("got %+v", r)
				}
				return err
			}},
		{"Iklim.GetGununHavaKalitesi", "/ibb/cevre/havadegerleri", `[{"BolgeAdi":"CIGLI","GazAdi":"PM10","OlcumDegeri":"28"}]`,
			func(ctx context.Context, c *client.Client) error {
				r, err := NewIklimEndpoint(c).GetGununHavaKalitesi(ctx)
				if err == nil && r[0].GazAdi != "PM10" {
					t.Errorf("got %+v", r)
				}
				return err
			}},
		{"Izban.GetIstasyonList", "/izban/istasyonlar", `[{"Boylam":"26.9669","IstasyonId":1,"Enlem":"38.7889","IstasyonSirasi":38,"IstasyonAdi":"Aliağa"}]`,
			func(ctx context.Context, c *client.Client) error {
				r, err := NewIzbanEndpoint(c).GetIstasyonList(ctx)
				if err == nil && (r[0].IstasyonID != 1 || r[0].Enlem != "38.7889") {
					t.Errorf("got %+v", r)
				}
				return err
			}},
		{"Vapur.GetCalismaGunleri", "/izdeniz/gunler", `[{"GunId":1,"Gun":"Pazartesi"}]`,
			func(ctx context.Context, c *client.Client) error {
				r, err := NewVapurEndpoint(c).GetCalismaGunleri(ctx)
				if err == nil && r[0] != (VapurGun{1, "Pazartesi"}) {
					t.Errorf("got %+v", r)
				}
				return err
			}},
		{"Vapur.GetHareketSaatleri", "/izdeniz/vapursaatleri/1/2/1/0", `[{"hatAdi":"Tüm hatlar","iskeleler":["1","2"],"seferSatirlari":[{"seferSaatleri":[{"VarisSaati":null,"KalkisSaati":"07:30:00"}],"IptalMi":false}]}]`,
			func(ctx context.Context, c *client.Client) error {
				r, err := NewVapurEndpoint(c).GetHareketSaatleri(ctx, "1", "2", 1, 0)
				if err == nil && *r[0].SeferSatirlari[0].SeferSaatleri[0].KalkisSaati != "07:30:00" {
					t.Errorf("got %+v", r)
				}
				return err
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newJSONTestClient(t, tt.wantPath, tt.body)
			if err := tt.call(context.Background(), c); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOtopark_GetUcretler(t *testing.T) {
	c := newCKANTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("resource_id") != OtoparkUcretResource || q.Get("limit") != "10" || q.Get("offset") != "20" {
			t.Errorf("query = %q", r.URL.RawQuery)
		}
		writeCKAN(w, map[string]any{"total": 32, "records": []map[string]any{{"_id": 1, "Otopark / Fiyat": "Konak Katlı Otoparkı", "0-2 saat": 150, "0-1 Saat": nil, "0-3 saat": ""}}})
	})
	res, err := NewOtoparkEndpoint(c).GetUcretler(context.Background(), 10, 20)
	if err != nil {
		t.Fatal(err)
	}
	r := res.Records[0]
	if res.Total != 32 || r.OtoparkAdi != "Konak Katlı Otoparkı" || r.Saat0_2 == nil || *r.Saat0_2 != 150 || r.Saat0_1 != nil {
		t.Errorf("got %+v", r)
	}
}

// newJSONTestClient serves body at wantPath under BaseURL and fails the test
// for any other path.
func newJSONTestClient(t *testing.T, wantPath, body string) *client.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != wantPath {
			t.Errorf("path = %q, want %q", r.URL.EscapedPath(), wantPath)
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := client.NewClient(client.WithHTTPClient(srv.Client()))
	c.BaseURL = srv.URL + "/"
	return c
}

func TestCSV_MissingColumnReported(t *testing.T) {
	// A file read with the wrong delimiter has one long header column.
	c := csvClient(csvTransport{eshotDuraklarCSV: "DURAK_ID,DURAK_ADI,ENLEM,BOYLAM,DURAKTAN_GECEN_HATLAR\n1,A,38,27,5\n"})
	_, err := NewEshotEndpoint(c).GetDuraklar(context.Background())
	if err == nil || !strings.Contains(err.Error(), "column DURAK_ID missing from header") {
		t.Errorf("err = %v", err)
	}
}

func TestEshot_AllHatGuzergahlari(t *testing.T) {
	c := csvClient(csvTransport{eshotHatGuzergahCSV: "HAT_NO;YON;BOYLAM;ENLEM\n5;1;26.99;38.39\n5;2;27.01;38.40\n6;1;x;38.39\n"})
	e := NewEshotEndpoint(c)

	var got []EshotHatGuzergah
	for p, err := range e.AllHatGuzergahlari(context.Background()) {
		if err != nil {
			break
		}
		got = append(got, p)
		if len(got) == 1 {
			break
		}
	}
	if len(got) != 1 || got[0].Yon != 1 {
		t.Errorf("early stop got %+v", got)
	}

	var n int
	var last error
	for _, err := range e.AllHatGuzergahlari(context.Background()) {
		if err != nil {
			last = err
			continue
		}
		n++
	}
	if n != 2 || last == nil || !strings.Contains(last.Error(), "row 3: column BOYLAM") {
		t.Errorf("n=%d err=%v", n, last)
	}
}

func TestCommaDelimitedSources(t *testing.T) {
	const hava = "https://acikveri.bizizmir.com/dataset/3712094a-ded4-40cf-ac94-2102eeb73cbc/resource/7b0edbda-350a-4240-b2c5-a4deb1b4bdfc/download/hava-kalitesi-olcum-istasyonlari.csv"
	const cigli = "https://acikveri.bizizmir.com/dataset/b43d973e-8b98-4572-a944-dc39373ab7cb/resource/b29426e4-39ae-4b89-8bbd-be6104161fb7/download/tramvay-cigili-durak-mesafeleri.csv"
	c := csvClient(csvTransport{
		hava:  "\uFEFF_id,BOLGE,ILCE,ISTASYON_ADI,ENLEM,BOYLAM\n1,6,ÇİĞLİ,ÇİĞLİ,38.498056,27.067778\n",
		cigli: "\"ISTASYON_ID\",\"ISTASYON_ADI\",\"ISTASYON_SIRASI\",\"MESAFE\"\n\"2\",\"SEMRA AKSU\",\"2\",\"880\"\n",
	})
	h, err := NewIklimEndpoint(c).GetHavaKalitesiIstasyonlari(context.Background())
	if err != nil || len(h) != 1 || h[0].Ilce != "ÇİĞLİ" || h[0].Boylam != "27.067778" {
		t.Errorf("hava = %+v, %v", h, err)
	}
	m, err := NewTramvayEndpoint(c).GetDurakMesafeleri(context.Background(), "cigili")
	if err != nil || len(m) != 1 || m[0].IstasyonAdi != "SEMRA AKSU" || m[0].Mesafe != "880" {
		t.Errorf("cigili = %+v, %v", m, err)
	}
}
