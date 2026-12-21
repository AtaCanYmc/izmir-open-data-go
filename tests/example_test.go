package tests_test

import (
	"context"
	"fmt"
	"log"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

func Example() {
	// 1. Initialize the client
	client_inst := client.NewClient()

	// 2. Initialize endpoints
	eshot := endpoints.NewEshotEndpoint(client_inst)
	cografi := endpoints.NewCografiEndpoint(client_inst)
	izsu := endpoints.NewIzsuEndpoint(client_inst)

	ctx := context.Background()

	// Example: ESHOT Approaching Buses
	buses, err := eshot.GetDuragaYaklasanOtobusList(ctx, 123)
	if err != nil {
		log.Printf("Error fetching buses: %v\n", err)
	} else {
		for _, b := range buses {
			fmt.Printf("Bus %s (%d) is %d stops away.\n", b.HatAdi, b.HatNumarasi, b.KalanDurakSayisi)
		}
	}

	// Example: Geographic Places (Islands and Peninsulas)
	islands, err := cografi.GetAdaYarimadaList(ctx)
	if err != nil {
		log.Printf("Error fetching islands: %v\n", err)
	} else {
		fmt.Printf("Found %d records.\n", islands.KayitSayisi)
	}

	// Example: IZSU Dam Status
	dams, err := izsu.GetBarajSuDurumu(ctx, endpoints.IzsuBarajSuDurumuOptions{})
	if err != nil {
		log.Printf("Error fetching dam statuses: %v\n", err)
	} else {
		for _, d := range dams.Data {
			name := ""
			if d.DamWellFacility.Name != nil {
				name = *d.DamWellFacility.Name
			}
			fmt.Printf("Dam %s is at %.2f%% capacity.\n", name, d.OccupancyRate)
		}
	}
}
