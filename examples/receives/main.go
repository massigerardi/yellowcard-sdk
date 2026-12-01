// Command receives validates a receive locally, then submits a Nigerian bank
// receive funded from the sandbox success account, gets it by ID and accepts
// it.
//
// The example only targets the YellowCard sandbox, and every run creates a new
// sandbox receive. Run it from the repository root:
//
//	cp .env.test.example .env.test   # fill in YC_API_KEY and YC_SECRET_KEY
//	go run ./examples/receives
//
// Variables already exported in the shell win over .env.test.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/shopspring/decimal"

	yellowcard "github.com/ambulando/yellowcard-sdk"
	"github.com/ambulando/yellowcard-sdk/internal/dotenv"
	"github.com/ambulando/yellowcard-sdk/receives"
	"github.com/ambulando/yellowcard-sdk/sandbox"
	"github.com/ambulando/yellowcard-sdk/shared"
)

func main() {
	client, err := sandboxClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	params := receiveParams()

	showLocalValidation(params)
	created := submitReceive(ctx, client, params)
	getReceive(ctx, client, created)
	acceptReceive(ctx, client, created)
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

// receiveParams returns an NG bank receive of 80000 NGN from a retail payer,
// funded from the sandbox success account, with a fresh sequence ID.
func receiveParams() receives.SubmitParams {
	return receives.SubmitParams{
		SequenceID:   "example-" + rand.Text(),
		ChannelType:  shared.ChannelTypeBank,
		Country:      "NG",
		Currency:     "NGN",
		LocalAmount:  &shared.Amount{Decimal: decimal.NewFromInt(80000)},
		CustomerType: shared.CustomerTypeRetail,
		CustomerUID:  "example-customer",
		Recipient: receives.Recipient{
			Name:               "Adaeze Okafor",
			Country:            "NG",
			Phone:              "+2348031234567",
			Email:              "adaeze.okafor@example.com",
			Address:            "14 Awolowo Road, Ikoyi, Lagos",
			DateOfBirth:        "05/14/1990",
			IDType:             "BVN",
			IDNumber:           "22212345678",
			AdditionalIDType:   "PASSPORT",
			AdditionalIDNumber: "A01234567",
		},
		Source: receives.Source{
			AccountType:   shared.AccountTypeBank,
			AccountNumber: sandbox.SuccessBankAccount,
			AccountName:   "Adaeze Okafor",
		},
	}
}

// showLocalValidation sets both Amount and LocalAmount on a copy of params and
// prints every violation Validate reports. It sends no request.
func showLocalValidation(params receives.SubmitParams) {
	params.Amount = &shared.Amount{Decimal: decimal.NewFromInt(50)}
	joined, ok := params.Validate().(interface{ Unwrap() []error })
	if !ok {
		log.Fatal("expected Validate to reject a receive with both amount and localAmount set")
	}
	fmt.Println("== Local validation (amount and localAmount both set) ==")
	for _, err := range joined.Unwrap() {
		var validationErr *shared.ValidationError
		if errors.As(err, &validationErr) {
			fmt.Printf("invalid %s: %s\n", validationErr.Field, validationErr.Message)
		}
	}
}

func submitReceive(ctx context.Context, client *yellowcard.Client, params receives.SubmitParams) *receives.Collection {
	created, err := client.Receives.Submit(ctx, params)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Submit ==")
	fmt.Printf("id=%s sequenceId=%s status=%s\n", created.ID, created.SequenceID, created.Status)
	return created
}

func getReceive(ctx context.Context, client *yellowcard.Client, created *receives.Collection) {
	receive, err := client.Receives.Get(ctx, created.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Get ==")
	fmt.Printf("id=%s sequenceId=%s status=%s\n", receive.ID, receive.SequenceID, receive.Status)
}

func acceptReceive(ctx context.Context, client *yellowcard.Client, created *receives.Collection) {
	accepted, err := client.Receives.Accept(ctx, created.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Accept ==")
	fmt.Printf("id=%s sequenceId=%s status=%s\n", accepted.ID, accepted.SequenceID, accepted.Status)
}
