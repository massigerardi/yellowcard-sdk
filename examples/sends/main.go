// Command sends picks an active NG bank network, submits a Nigerian bank
// Africa send to the sandbox success account through the Sends service, looks
// it up by its sequence ID (the recovery lookup) until it awaits approval and
// accepts it.
//
// The example only targets the YellowCard sandbox, and every run creates a new
// sandbox send. Run it from the repository root:
//
//	cp .env.test.example .env.test   # fill in YC_API_KEY and YC_SECRET_KEY
//	go run ./examples/sends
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
	"time"

	"github.com/shopspring/decimal"

	yellowcard "github.com/ambulando/yellowcard-sdk"
	"github.com/ambulando/yellowcard-sdk/internal/dotenv"
	"github.com/ambulando/yellowcard-sdk/payments"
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
	network := payoutNetwork(ctx, client)
	params := sendParams(network)

	created := submitSend(ctx, client, params)
	waitForPendingApproval(ctx, client, created)
	acceptSend(ctx, client, created)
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

// payoutNetwork returns the first active NG bank network with a single code,
// whose ID and code the send destination needs.
func payoutNetwork(ctx context.Context, client *yellowcard.Client) referencedata.Network {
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

// sendParams returns an NG bank send of 16000 NGN from a retail sender to the
// sandbox success account on network, with a fresh sequence ID.
func sendParams(network referencedata.Network) payments.SubmitParams {
	return payments.SubmitParams{
		SequenceID:   "example-" + rand.Text(),
		ChannelType:  shared.ChannelTypeBank,
		Country:      "NG",
		Currency:     "NGN",
		LocalAmount:  &shared.Amount{Decimal: decimal.NewFromInt(16000)},
		Reason:       "bills",
		CustomerType: shared.CustomerTypeRetail,
		CustomerUID:  "example-customer",
		Sender: payments.Sender{
			Name:               "Adaeze Okafor",
			Country:            "NG",
			Phone:              "+2348031234567",
			Address:            "14 Awolowo Road, Ikoyi, Lagos",
			DateOfBirth:        "05/14/1990",
			Email:              "adaeze.okafor@example.com",
			IDNumber:           "A01234567",
			IDType:             "PASSPORT",
			AdditionalIDType:   "BVN",
			AdditionalIDNumber: "22212345678",
		},
		Destination: payments.Destination{
			AccountType:   shared.AccountTypeBank,
			AccountName:   "Chidi Okonkwo",
			AccountNumber: sandbox.SuccessBankAccount,
			AccountBank:   network.Code.Value,
			NetworkID:     network.ID,
		},
	}
}

func submitSend(ctx context.Context, client *yellowcard.Client, params payments.SubmitParams) *shared.Payment {
	created, err := client.Sends.Submit(ctx, params)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Submit ==")
	fmt.Printf("id=%s sequenceId=%s status=%s\n", created.ID, created.SequenceID, created.Status)
	return created
}

// waitForPendingApproval looks the send up by its sequence ID once a second,
// at most 30 times, until it is pending_approval. A new send is created for a
// moment and Accept rejects it until then (CD-44).
func waitForPendingApproval(ctx context.Context, client *yellowcard.Client, created *shared.Payment) {
	fmt.Println("== Get by sequence ID ==")
	status := created.Status
	for attempt := 0; attempt < 30; attempt++ {
		time.Sleep(time.Second)
		send, err := client.Sends.GetBySequenceID(ctx, created.SequenceID)
		if shared.IsNotFound(err) {
			continue // a lookup can lag behind the create (D-16)
		}
		if err != nil {
			log.Fatalf("get send by sequence ID %s (last status %s): %v", created.SequenceID, status, err)
		}
		status = send.Status
		fmt.Printf("id=%s sequenceId=%s status=%s\n", send.ID, send.SequenceID, send.Status)
		if status == shared.StatusPendingApproval {
			return
		}
		if status != shared.StatusCreated {
			log.Fatalf("send %s reached %s before approval", created.SequenceID, status)
		}
	}
	log.Fatalf("send %s not pending_approval after 30 attempts: last status %s", created.SequenceID, status)
}

func acceptSend(ctx context.Context, client *yellowcard.Client, created *shared.Payment) {
	accepted, err := client.Sends.Accept(ctx, created.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Accept ==")
	fmt.Printf("id=%s sequenceId=%s status=%s\n", accepted.ID, accepted.SequenceID, accepted.Status)
}
