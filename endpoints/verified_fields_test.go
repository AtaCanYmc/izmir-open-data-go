package endpoints

import (
	"encoding/json"
	"testing"
)

func TestVerifiedModelFieldsDecode(t *testing.T) {
	var ecz Eczane
	if err := json.Unmarshal([]byte(`{"EczaneId":12,"BolgeId":3,"IlceId":5,"Adi":"Konak","UzaklikMetre":120.5}`), &ecz); err != nil {
		t.Fatal(err)
	}
	if ecz.EczaneID != 12 || ecz.BolgeID != 3 || ecz.IlceID == nil || *ecz.IlceID != 5 || ecz.UzaklikMetre == nil || *ecz.UzaklikMetre != 120.5 {
		t.Fatalf("unexpected Eczane: %+v", ecz)
	}

	var tesis IzsuTesis
	if err := json.Unmarshal([]byte(`{"id":"u1","entityStatus":1,"lang":"tr"}`), &tesis); err != nil {
		t.Fatal(err)
	}
	if tesis.EntityStatus == nil || *tesis.EntityStatus != 1 || tesis.Lang == nil || *tesis.Lang != "tr" {
		t.Fatalf("unexpected IzsuTesis: %+v", tesis)
	}

	var pkg CKANPackage
	if err := json.Unmarshal([]byte(`{"id":"p1","state":"active","type":"dataset","isopen":true,"maintainer_email":"a@b.tr","resources":[{"id":"r1","state":"active","position":0,"mimetype":"text/csv"}]}`), &pkg); err != nil {
		t.Fatal(err)
	}
	if pkg.State != "active" || !pkg.IsOpen || pkg.MaintainerEmail == nil || *pkg.MaintainerEmail != "a@b.tr" || len(pkg.Resources) != 1 || pkg.Resources[0].Mimetype == nil || *pkg.Resources[0].Mimetype != "text/csv" {
		t.Fatalf("unexpected CKANPackage: %+v", pkg)
	}
}
