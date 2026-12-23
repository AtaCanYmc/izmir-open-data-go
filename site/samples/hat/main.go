package main

import (
	"context"
	"fmt"
	"log"

	izmir "github.com/AtaCanYmc/izmir-open-data-go"
)

func main() {
	ctx := context.Background()
	api := izmir.New()

	nokta := 0
	for n, err := range api.Eshot.AllHatGuzergahlari(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		if n.HatNo == 200 {
			nokta++
		}
	}
	fmt.Println("200 numaralı hat:", nokta, "nokta")
}
