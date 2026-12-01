// Command fees calls every Fees method against the YellowCard sandbox: it gets
// the send fee config for NG/NGN bank, quotes a Sell of 100 USDT on TRC20 for
// NGN through the first active NG withdraw channel, and resolves the sandbox
// success bank account on the first active NG bank network. It prints only
// whether the account holder was resolved, never the name.
//
// The example only targets the YellowCard sandbox, is read-only and creates
// nothing. Run it from the repository root:
//
//	cp .env.test.example .env.test   # fill in YC_API_KEY and YC_SECRET_KEY
//	go run ./examples/fees
//
// Variables already exported in the shell win over .env.test.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/shopspring/decimal"

	yellowcard "github.com/ambulando/yellowcard-sdk"
	"github.com/ambulando/yellowcard-sdk/fees"
	"github.com/ambulando/yellowcard-sdk/internal/dotenv"
	"github.com/ambulando/yellowcard-sdk/referencedata"
	"github.com/ambulando/yellowcard-sdk/sandbox"
	"github.com/ambulando/yellowcard-sdk/shared"
)

func main() {
	client, err := sandboxClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	printFeeConfig(ctx, client)
	printQuote(ctx, client, withdrawChannel(ctx, client))
	printBankAccount(ctx, client, bankNetwork(ctx, client))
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

// printFeeConfig prints the service-fee and partner-fee schedules for an NG
// bank send in NGN. The sandbox returns only the service fee, so the partner
// fee prints as zeros (CD-49).
func printFeeConfig(ctx context.Context, client *yellowcard.Client) {
	config, err := client.Fees.GetConfig(ctx, fees.ConfigGetParams{
		TransactionType:  fees.TransactionTypeSend,
		Country:          "NG",
		Currency:         "NGN",
		ChannelType:      shared.ChannelTypeBank,
		DirectSettlement: new(false),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Fee config (send, NG/NGN bank) ==")
	printSchedule("serviceFee", config.ServiceFee)
	printSchedule("partnerFee", config.PartnerFee)
}

func printSchedule(name string, schedule fees.Schedule) {
	fmt.Printf("%s: min=%s percentage=%s flat=%s max=%s tiers=%d\n",
		name, schedule.MinFeeLocal, schedule.FeePercentage, schedule.FlatFeeLocal, schedule.MaxFeeLocal, len(schedule.TieredFees))
}

// withdrawChannel returns the first active NG withdraw channel, the kind of
// channel a Sell quote needs (CD-50).
func withdrawChannel(ctx context.Context, client *yellowcard.Client) referencedata.Channel {
	channels, err := client.ReferenceData.ListChannels(ctx, referencedata.ChannelListParams{Country: "NG"})
	if err != nil {
		log.Fatal(err)
	}
	for _, channel := range channels {
		if channel.Status == referencedata.ChannelStatusActive && channel.RampType == referencedata.RampTypeWithdraw {
			return channel
		}
	}
	log.Fatal("no active NG withdraw channel to quote through")
	return referencedata.Channel{}
}

func printQuote(ctx context.Context, client *yellowcard.Client, channel referencedata.Channel) {
	quote, err := client.Fees.GetQuote(ctx, fees.QuoteGetParams{
		Currency:        "NGN",
		CryptoAmount:    &shared.Amount{Decimal: decimal.NewFromInt(100)},
		Coin:            "USDT",
		Network:         "TRC20",
		ChannelID:       channel.ID,
		TransactionType: fees.QuoteTransactionTypeSell,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Quote (Sell 100 USDT, TRC20, NGN) ==")
	fmt.Printf("channelId=%s rateLocal=%s fiatReceived=%s\n", quote.ChannelID, quote.RateLocal, quote.FiatReceived)
	fmt.Printf("serviceFeeLocal=%s partnerFeeLocal=%s networkFeeLocal=%s\n", quote.ServiceFeeLocal, quote.PartnerFeeLocal, quote.NetworkFeeLocal)
	fmt.Printf("expireAt=%s\n", quote.ExpireAt)
}

// bankNetwork returns the first active NG bank network with a single code,
// the network the sandbox resolves bank accounts on (CD-51).
func bankNetwork(ctx context.Context, client *yellowcard.Client) referencedata.Network {
	networks, err := client.ReferenceData.ListNetworks(ctx, referencedata.NetworkListParams{Country: "NG"})
	if err != nil {
		log.Fatal(err)
	}
	for _, network := range networks {
		if network.Status == referencedata.NetworkStatusActive && network.AccountNumberType == referencedata.AccountNumberTypeBank && network.Code.Value != "" {
			return network
		}
	}
	log.Fatal("no active NG bank network with a single code")
	return referencedata.Network{}
}

// printBankAccount resolves the sandbox success account on network. The
// account holder name is PII, so it prints only whether it was resolved.
func printBankAccount(ctx context.Context, client *yellowcard.Client, network referencedata.Network) {
	account, err := client.Fees.ResolveBankAccount(ctx, fees.BankAccountResolveParams{
		AccountNumber: sandbox.SuccessBankAccount,
		NetworkID:     network.ID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Bank account resolution ==")
	fmt.Printf("accountBank=%s accountNameResolved=%t\n", account.AccountBank, account.AccountName != "")
}
