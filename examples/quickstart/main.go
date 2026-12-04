// Command quickstart reads sandbox credentials from YC_API_KEY and
// YC_SECRET_KEY, then lists the NGN exchange rates and the active payment
// channels for Ghana from the YellowCard sandbox.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	yellowcard "github.com/massigerardi/yellowcard-sdk"
	"github.com/massigerardi/yellowcard-sdk/referencedata"
)

func main() {
	apiKey := os.Getenv("YC_API_KEY")
	secretKey := os.Getenv("YC_SECRET_KEY")
	if apiKey == "" || secretKey == "" {
		log.Fatal("set YC_API_KEY and YC_SECRET_KEY to your sandbox credentials")
	}

	client, err := yellowcard.New(apiKey, secretKey, yellowcard.WithSandbox())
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
