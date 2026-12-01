// Command referencedata calls every ReferenceData method against the
// YellowCard sandbox and prints rates, active channels, active networks,
// crypto channels, the country config and account balances for Nigeria.
//
// Run it from the repository root:
//
//	cp .env.test.example .env.test   # fill in YC_API_KEY and YC_SECRET_KEY
//	go run ./examples/referencedata
//
// Variables already exported in the shell win over .env.test. The example
// always targets the sandbox.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"

	yellowcard "github.com/ambulando/yellowcard-sdk"
	"github.com/ambulando/yellowcard-sdk/internal/dotenv"
	"github.com/ambulando/yellowcard-sdk/referencedata"
)

func main() {
	client, err := sandboxClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	printRates(ctx, client)
	printActiveChannels(ctx, client)
	printActiveNetworks(ctx, client)
	printCryptoChannels(ctx, client)
	printCountryConfig(ctx, client)
	printAccountBalances(ctx, client)
}

// sandboxClient loads .env.test when present and builds a sandbox Client from
// YC_API_KEY and YC_SECRET_KEY. It returns an error when either is empty.
func sandboxClient() (*yellowcard.Client, error) {
	if err := dotenv.Load(".env.test"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	apiKey := os.Getenv("YC_API_KEY")
	secretKey := os.Getenv("YC_SECRET_KEY")
	if apiKey == "" || secretKey == "" {
		return nil, errors.New("YC_API_KEY and YC_SECRET_KEY must be set: copy .env.test.example to .env.test and fill them in, or export them")
	}
	return yellowcard.New(apiKey, secretKey, yellowcard.WithSandbox())
}

func printRates(ctx context.Context, client *yellowcard.Client) {
	rates, err := client.ReferenceData.ListRates(ctx, referencedata.RateListParams{Currency: "NGN"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Rates (NGN) ==")
	for _, rate := range rates {
		fmt.Printf("%s: buy=%s sell=%s\n", rate.Code, rate.Buy, rate.Sell)
	}
}

func printActiveChannels(ctx context.Context, client *yellowcard.Client) {
	channels, err := client.ReferenceData.ListChannels(ctx, referencedata.ChannelListParams{Country: "NG"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Active channels (NG) ==")
	for _, channel := range channels {
		if channel.Status != referencedata.ChannelStatusActive {
			continue
		}
		fmt.Printf("%s: type=%s currency=%s ramp=%s\n", channel.ID, channel.ChannelType, channel.Currency, channel.RampType)
	}
}

func printActiveNetworks(ctx context.Context, client *yellowcard.Client) {
	networks, err := client.ReferenceData.ListNetworks(ctx, referencedata.NetworkListParams{Country: "NG"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Active networks (NG) ==")
	for _, network := range networks {
		if network.Status != referencedata.NetworkStatusActive {
			continue
		}
		fmt.Printf("%s: %s type=%s\n", network.ID, network.Name, network.ChannelType)
	}
}

func printCryptoChannels(ctx context.Context, client *yellowcard.Client) {
	cryptoChannels, err := client.ReferenceData.ListCryptoChannels(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Crypto channels ==")
	for _, cryptoChannel := range cryptoChannels {
		fmt.Printf("%s: defaultNetwork=%s enabled=%t\n", cryptoChannel.Code, cryptoChannel.DefaultNetwork, cryptoChannel.Enabled)
	}
}

func printCountryConfig(ctx context.Context, client *yellowcard.Client) {
	config, err := client.ReferenceData.GetCountryConfig(ctx, referencedata.CountryConfigGetParams{Country: "NG", Currency: "NGN"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Country config (NG/NGN) ==")
	fmt.Printf("receive=%s min=%s max=%s\n", config.Receive, config.ReceiveMin, config.ReceiveMax)
	fmt.Printf("send=%s min=%s max=%s\n", config.Send, config.SendMin, config.SendMax)
}

func printAccountBalances(ctx context.Context, client *yellowcard.Client) {
	balances, err := client.ReferenceData.ListAccountBalances(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Account balances ==")
	for _, balance := range balances {
		fmt.Printf("%s: available=%s %s\n", balance.CurrencyType, balance.Available, balance.Currency)
	}
}
