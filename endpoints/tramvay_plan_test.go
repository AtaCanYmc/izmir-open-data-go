package endpoints

import (
	"context"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

func TestTramvay_GetPlanlananSeferSayilariTyped(t *testing.T) {
	csvBody := "YIL;AY;IZMIR_METROSU;KARSIYAKA_TRAMVAYI_VE_CIGLI_TRAMVAYI;KONAK_TRAMVAYI\n2020;1;15195;8498;11642\n"
	c := client.NewClient(client.WithHTTPClient(staticHTTPClient{body: csvBody}))
	got, err := NewTramvayEndpoint(c).GetPlanlananSeferSayilariTyped(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Yil != 2020 || got[0].Ay != 1 || got[0].IzmirMetrosu != 15195 || got[0].KarsiyakaVeCigliTramvayi != 8498 || got[0].KonakTramvayi != 11642 {
		t.Fatalf("got = %+v", got)
	}
}
