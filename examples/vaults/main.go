// Command vaults calls every Vaults method against the YellowCard sandbox: it
// gets the custody crypto config, tries to create a vault, lists the vaults,
// gets the created vault (or the first listed one) with its assets and
// generates its USDT_TRC20 deposit address.
//
// The example only targets the YellowCard sandbox. Each run tries to create one
// vault, which the API offers no way to delete. The sandbox currently answers
// every vault create with HTTP 500 InternalServerError, so the example prints
// that and continues with the first listed vault (CD-53). GenerateAddress
// returns the existing address on repeat runs. Run it from the repository
// root:
//
//	cp .env.test.example .env.test   # fill in YC_API_KEY and YC_SECRET_KEY
//	go run ./examples/vaults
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
	"maps"
	"net/http"
	"os"
	"slices"

	yellowcard "github.com/ambulando/yellowcard-sdk"
	"github.com/ambulando/yellowcard-sdk/internal/dotenv"
	"github.com/ambulando/yellowcard-sdk/shared"
	"github.com/ambulando/yellowcard-sdk/vaults"
)

// depositToken is the token the example generates a deposit address for.
const depositToken = "USDT_TRC20"

func main() {
	client, err := sandboxClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	printCryptoConfig(ctx, client)
	created := createVault(ctx, client)
	vaultID := pickVaultID(created, listVaults(ctx, client))
	printVault(ctx, client, vaultID)
	printDepositAddress(ctx, client, vaultID)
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

// printCryptoConfig prints one line per token and network, with the networks
// of each token in sorted order.
func printCryptoConfig(ctx context.Context, client *yellowcard.Client) {
	config, err := client.Vaults.GetConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Crypto config ==")
	for _, token := range config {
		for _, networkKey := range slices.Sorted(maps.Keys(token.Networks)) {
			network := token.Networks[networkKey]
			fmt.Printf("code=%s network=%s requiresMemo=%t addressRegex=%s\n",
				token.Code, networkKey, network.RequiresMemo, network.AddressRegex)
		}
	}
}

// createVault creates a vault with a unique name. It returns nil when the
// sandbox answers with HTTP 500 InternalServerError (CD-53), and stops the
// example on any other error.
func createVault(ctx context.Context, client *yellowcard.Client) *vaults.Vault {
	vault, err := client.Vaults.Create(ctx, vaults.CreateParams{Name: "example-" + rand.Text()})
	fmt.Println("== Create vault ==")
	var apiErr *shared.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusInternalServerError && apiErr.Code == "InternalServerError" {
		fmt.Println("the sandbox answers vault creation with HTTP 500 InternalServerError (CD-53); continuing with the first listed vault")
		return nil
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("id=%s name=%s\n", vault.ID, vault.Name)
	return vault
}

func listVaults(ctx context.Context, client *yellowcard.Client) []vaults.Vault {
	list, err := client.Vaults.List(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Vaults ==")
	fmt.Printf("count=%d\n", len(list))
	for _, vault := range list {
		fmt.Printf("id=%s name=%s\n", vault.ID, vault.Name)
	}
	return list
}

// pickVaultID returns the created vault's ID, or else the first listed
// vault's ID.
func pickVaultID(created *vaults.Vault, list []vaults.Vault) string {
	if created != nil {
		return created.ID
	}
	if len(list) == 0 {
		log.Fatal("no vault to use: the create failed and the account lists no vaults")
	}
	return list[0].ID
}

func printVault(ctx context.Context, client *yellowcard.Client, vaultID string) {
	vault, err := client.Vaults.Get(ctx, vaultID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("== Vault %s ==\n", vaultID)
	fmt.Printf("name=%s assets=%d\n", vault.Name, len(vault.Assets))
	for _, asset := range vault.Assets {
		fmt.Printf("asset=%s available=%s pending=%s depositAddress=%s\n",
			asset.ID, asset.Available, asset.Pending, asset.DepositAddress)
	}
}

// printDepositAddress generates the vault's deposit address for depositToken.
// A repeat run returns the same address.
func printDepositAddress(ctx context.Context, client *yellowcard.Client, vaultID string) {
	address, err := client.Vaults.GenerateAddress(ctx, vaults.AddressGenerateParams{VaultID: vaultID, Token: depositToken})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("== Deposit address (%s) ==\n", depositToken)
	fmt.Printf("address=%s token=%s vaultId=%s\n", address.Address, address.Token, address.VaultID)
}
