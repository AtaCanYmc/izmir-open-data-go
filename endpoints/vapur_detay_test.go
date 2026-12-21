package endpoints

import (
	"context"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

func TestVapur_GetDetayListTyped(t *testing.T) {
	csvBody := "GEMI_ADI;GEMI_TIPI;YOLCU_KAPASITESI;ARAC_KAPASITESI;BISIKLET_PARK_YERI_KAPASITESI;ENGELLI_ERISIMINE_UYGUNLUK;ENGELLI_ASANSORU_SAYISI;ERKEK_TUVALETI_SAYISI;KADIN_TUVALETI_SAYISI;ENGELLI_TUVALETI_SAYISI;BEBEK_BAKIM_ODASI_SAYISI;BUFE_VEYA_OTOMAT;EVCIL_HAYVAN_TASIMA_KAFESI_SAYISI;WIZMIRNET_KABLOSUZ_INTERNET\n" +
		"ÇAKABEY;Yolcu Gemisi;426;-;13;Var;-;1;1;1;1;Var;3;Var\n"

	c := client.NewClient(client.WithHTTPClient(staticHTTPClient{body: csvBody}))
	got, err := NewVapurEndpoint(c).GetDetayListTyped(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].GemiAdi != "ÇAKABEY" || got[0].YolcuKapasitesi != "426" || got[0].AracKapasitesi != "-" {
		t.Fatalf("got = %+v", got)
	}
}
