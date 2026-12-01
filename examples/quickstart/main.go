package main

import (
	"context"
	"fmt"
	"log"

	yellowcard "github.com/ambulando/yellowcard-sdk"
	"github.com/ambulando/yellowcard-sdk/referencedata"
)

func main() {
	client, err := yellowcard.New(
		"your-api-key",
		"your-secret-key",
		yellowcard.WithSandbox(),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// List exchange rates for NGN
	rates, err := client.ReferenceData.ListRates(ctx, referencedata.RateListParams{Currency: "NGN"})
	if err != nil {
		log.Fatal(err)
	}
	for _, r := range rates {
		fmt.Printf("%s: buy=%s sell=%s\n", r.Code, r.Buy, r.Sell)
	}

	// List payment channels for Ghana
	channels, err := client.ReferenceData.ListChannels(ctx, referencedata.ChannelListParams{Country: "GH"})
	if err != nil {
		log.Fatal(err)
	}
	for _, ch := range channels {
		if ch.Status != referencedata.ChannelStatusActive {
			continue
		}
		fmt.Printf("channel: %s — %s (%s)\n", ch.ID, ch.ChannelType, ch.Currency)
	}
}
