package izmir

import (
	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

// Izmir represents the main client wrapper that holds all endpoints.
type Izmir struct {
	Client *client.Client

	Afetler       *endpoints.AfetlerEndpoint
	Bisim         *endpoints.BisimEndpoint
	CKAN          *endpoints.CKANEndpoint
	Cografi       *endpoints.CografiEndpoint
	Eczaneler     *endpoints.EczanelerEndpoint
	Egitim        *endpoints.EgitimEndpoint
	Eshot         *endpoints.EshotEndpoint
	Etkinlikler   *endpoints.EtkinliklerEndpoint
	Hizmet        *endpoints.HizmetEndpoint
	Iklim         *endpoints.IklimEndpoint
	Itfaiye       *endpoints.ItfaiyeEndpoint
	Izban         *endpoints.IzbanEndpoint
	IzmirimKart   *endpoints.IzmirimKartEndpoint
	Izsu          *endpoints.IzsuEndpoint
	Iztek         *endpoints.IztekEndpoint
	Izum          *endpoints.IzumEndpoint
	Kamu          *endpoints.KamuEndpoint
	Kutuphane     *endpoints.KutuphaneEndpoint
	Metro         *endpoints.MetroEndpoint
	Muhtarliklar  *endpoints.MuhtarliklarEndpoint
	Otopark       *endpoints.OtoparkEndpoint
	Pazarlar      *endpoints.PazarlarEndpoint
	Plaj          *endpoints.PlajEndpoint
	Saglik        *endpoints.SaglikEndpoint
	Sosyal        *endpoints.SosyalEndpoint
	Spor          *endpoints.SporEndpoint
	Taksi         *endpoints.TaksiEndpoint
	Tarihi        *endpoints.TarihiEndpoint
	Trafik        *endpoints.TrafikEndpoint
	Tramvay       *endpoints.TramvayEndpoint
	Tren          *endpoints.TrenEndpoint
	TuruncuCember *endpoints.TuruncuCemberEndpoint
	Tuvalet       *endpoints.TuvaletEndpoint
	Vapur         *endpoints.VapurEndpoint
	Wizmirnet     *endpoints.WizmirnetEndpoint
}

// New creates a new Izmir Open Data client instance with all endpoints initialized.
func New(opts ...client.ClientOption) *Izmir {
	c := client.NewClient(opts...)
	return &Izmir{
		Client:        c,
		Afetler:       endpoints.NewAfetlerEndpoint(c),
		Bisim:         endpoints.NewBisimEndpoint(c),
		CKAN:          endpoints.NewCKANEndpoint(c),
		Cografi:       endpoints.NewCografiEndpoint(c),
		Eczaneler:     endpoints.NewEczanelerEndpoint(c),
		Egitim:        endpoints.NewEgitimEndpoint(c),
		Eshot:         endpoints.NewEshotEndpoint(c),
		Etkinlikler:   endpoints.NewEtkinliklerEndpoint(c),
		Hizmet:        endpoints.NewHizmetEndpoint(c),
		Iklim:         endpoints.NewIklimEndpoint(c),
		Itfaiye:       endpoints.NewItfaiyeEndpoint(c),
		Izban:         endpoints.NewIzbanEndpoint(c),
		IzmirimKart:   endpoints.NewIzmirimKartEndpoint(c),
		Izsu:          endpoints.NewIzsuEndpoint(c),
		Iztek:         endpoints.NewIztekEndpoint(c),
		Izum:          endpoints.NewIzumEndpoint(c),
		Kamu:          endpoints.NewKamuEndpoint(c),
		Kutuphane:     endpoints.NewKutuphaneEndpoint(c),
		Metro:         endpoints.NewMetroEndpoint(c),
		Muhtarliklar:  endpoints.NewMuhtarliklarEndpoint(c),
		Otopark:       endpoints.NewOtoparkEndpoint(c),
		Pazarlar:      endpoints.NewPazarlarEndpoint(c),
		Plaj:          endpoints.NewPlajEndpoint(c),
		Saglik:        endpoints.NewSaglikEndpoint(c),
		Sosyal:        endpoints.NewSosyalEndpoint(c),
		Spor:          endpoints.NewSporEndpoint(c),
		Taksi:         endpoints.NewTaksiEndpoint(c),
		Tarihi:        endpoints.NewTarihiEndpoint(c),
		Trafik:        endpoints.NewTrafikEndpoint(c),
		Tramvay:       endpoints.NewTramvayEndpoint(c),
		Tren:          endpoints.NewTrenEndpoint(c),
		TuruncuCember: endpoints.NewTuruncuCemberEndpoint(c),
		Tuvalet:       endpoints.NewTuvaletEndpoint(c),
		Vapur:         endpoints.NewVapurEndpoint(c),
		Wizmirnet:     endpoints.NewWizmirnetEndpoint(c),
	}
}
