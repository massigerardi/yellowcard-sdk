// Command transactions calls every Transactions method against the YellowCard
// sandbox: it estimates the fee of a USDT_TRC20 send, picks the first two
// listed vaults, creates an INTERNAL custody send between them, gets the send
// and lists up to two pages of the source vault's custody transactions.
//
// The example only targets the YellowCard sandbox. The sandbox answers the fee
// estimate with HTTP 500 InternalServerError, so the example prints that and
// continues (CD-61). Each run creates one INTERNAL custody send of 1 USDT_TRC20
// from the first listed vault to the second. It looks the send up by its transaction ID, because the sandbox
// answers sequence-ID lookups of a new send with 404 (CD-37). Run it from the
// repository root:
//
//	cp .env.test.example .env.test   # fill in YC_API_KEY and YC_SECRET_KEY
//	go run ./examples/transactions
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
	"net/http"
	"os"
	"time"

	"github.com/shopspring/decimal"

	yellowcard "github.com/massigerardi/yellowcard-sdk"
	"github.com/massigerardi/yellowcard-sdk/shared"
	"github.com/massigerardi/yellowcard-sdk/transactions"
)

// sendToken is the token the example estimates and sends.
const sendToken = "USDT_TRC20"

// endUserID identifies the end user of the send. YellowCard support says
// custody sends need an endUserId UUID.
const endUserID = "3f1c9a52-7b4e-4d2a-9c8e-5a6b7c8d9e0f"

// sendAmount is the amount the example estimates and sends, in token units.
var sendAmount = shared.Amount{Decimal: decimal.NewFromInt(1)}

func main() {
	client, err := sandboxClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	printFeeEstimate(ctx, client)
	sourceVaultID, destinationVaultID := vaultPair(ctx, client)
	created := createSend(ctx, client, sourceVaultID, destinationVaultID)
	printSend(ctx, client, created.ID)
	printTransactions(ctx, client, sourceVaultID)
}

// sandboxClient loads .env.test when present and builds a sandbox Client from
// YC_API_KEY and YC_SECRET_KEY. It returns an error when either is empty.
func sandboxClient() (*yellowcard.Client, error) {
	if err := loadEnvFile(".env.test"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	apiKey := os.Getenv("YC_API_KEY")
	secretKey := os.Getenv("YC_SECRET_KEY")
	if apiKey == "" || secretKey == "" {
		return nil, errors.New("YC_API_KEY and YC_SECRET_KEY must be set: copy .env.test.example to .env.test and fill them in, or export them")
	}
	return yellowcard.New(apiKey, secretKey, yellowcard.WithSandbox())
}

// printFeeEstimate prints the fee estimate of the send. It returns after one
// line when the sandbox answers with HTTP 500 InternalServerError (CD-61), and
// stops the example on any other error.
func printFeeEstimate(ctx context.Context, client *yellowcard.Client) {
	fee, err := client.Transactions.EstimateSendFee(ctx, transactions.CustodySendFeeEstimateParams{Token: sendToken, Amount: &sendAmount})
	fmt.Printf("== Fee estimate (%s) ==\n", sendToken)
	var apiErr *shared.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusInternalServerError && apiErr.Code == "InternalServerError" {
		fmt.Println("the sandbox cannot estimate custody send fees and answers with HTTP 500 InternalServerError (CD-61); continuing with the vault pair")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("gasFee=%s gasToken=%s\n", fee.GasFee, fee.GasToken)
}

// vaultPair returns the first listed vault as the source and the second as the
// destination of the INTERNAL send.
func vaultPair(ctx context.Context, client *yellowcard.Client) (string, string) {
	list, err := client.Vaults.List(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if len(list) < 2 {
		log.Fatalf("an INTERNAL send needs two vaults, but the account lists %d, and the sandbox cannot create vaults (CD-53)", len(list))
	}
	fmt.Println("== Vaults ==")
	fmt.Printf("source=%s destination=%s\n", list[0].ID, list[1].ID)
	return list[0].ID, list[1].ID
}

// createSend sends sendAmount of sendToken from the source vault to the
// destination vault, with a fresh sequence ID.
func createSend(ctx context.Context, client *yellowcard.Client, sourceVaultID, destinationVaultID string) *shared.CustodyTransaction {
	created, err := client.Transactions.CreateSend(ctx, transactions.CustodySendCreateParams{
		Token:  sendToken,
		Amount: sendAmount,
		Destination: transactions.CustodyDestination{
			Type:    shared.CustodyDestinationTypeInternal,
			VaultID: destinationVaultID,
		},
		VaultID:    sourceVaultID,
		SequenceID: "example-" + rand.Text(),
		EndUserID:  endUserID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Create send ==")
	fmt.Printf("id=%s sequenceId=%s destinationType=%s status=%s\n",
		created.ID, created.SequenceID, created.DestinationType, created.Status)
	return created
}

// printSend looks the send up by its transaction ID once a second, at most 5
// times, because a lookup can lag behind the create. The sandbox answers a
// sequence-ID lookup of a new send with 404 (CD-37).
func printSend(ctx context.Context, client *yellowcard.Client, transactionID string) {
	for attempt := 0; attempt < 5; attempt++ {
		send, err := client.Transactions.GetSend(ctx, transactionID)
		if shared.IsNotFound(err) {
			time.Sleep(time.Second)
			continue
		}
		if err != nil {
			log.Fatalf("get send %s: %v", transactionID, err)
		}
		networkFee := "none"
		if send.NetworkFee != nil {
			networkFee = send.NetworkFee.String()
		}
		fmt.Println("== Get send ==")
		fmt.Printf("id=%s sequenceId=%s status=%s token=%s amount=%s networkFee=%s\n",
			send.ID, send.SequenceID, send.Status, send.Token, send.Amount, networkFee)
		return
	}
	log.Fatalf("send %s not found after 5 attempts", transactionID)
}

// printTransactions prints the source vault's custody transactions of the last
// 30 days, today included, five per page, and follows the next cursor once.
// The sandbox treats the end date as exclusive (CD-38), so the window ends
// tomorrow.
func printTransactions(ctx context.Context, client *yellowcard.Client, vaultID string) {
	now := time.Now()
	params := transactions.CustodyTransactionListParams{
		VaultID:   vaultID,
		StartDate: now.AddDate(0, 0, -30),
		EndDate:   now.AddDate(0, 0, 1),
		PageSize:  5,
	}
	page := listTransactions(ctx, client, params, 1)
	if page.Pagination.NextCursor == "" {
		return
	}
	params.Cursor = page.Pagination.NextCursor
	listTransactions(ctx, client, params, 2)
}

func listTransactions(ctx context.Context, client *yellowcard.Client, params transactions.CustodyTransactionListParams, pageNumber int) *transactions.CustodyTransactionPage {
	page, err := client.Transactions.List(ctx, params)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("== Transactions (page %d) ==\n", pageNumber)
	fmt.Printf("total=%d\n", page.Pagination.Total)
	for _, transaction := range page.Transactions {
		fmt.Printf("id=%s type=%s status=%s token=%s amount=%s\n",
			transaction.ID, transaction.Type, transaction.Status, transaction.Token, transaction.Amount)
	}
	return page
}
