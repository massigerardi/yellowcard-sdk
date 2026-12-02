// Command webhooks shows both sides of YellowCard webhooks against the sandbox.
//
// With no argument it manages registrations: it creates an active webhook on
// an example.com URL, lists the registrations, pauses the new webhook with a
// partial update and deletes it, printing only IDs, states and active flags.
// Each run creates and deletes one registration, and it still deletes the
// webhook when the list or the update fails.
//
// With serve it runs webhooks.WebhookHandler on
// http://localhost:8080/webhooks/yellowcard. It verifies each delivery with
// the secret key from .env.test and logs the event type, family, ID, sequence
// ID and status of each verified one. It sends no request to YellowCard.
//
// The example only targets the YellowCard sandbox. Run it from the repository
// root:
//
//	cp .env.test.example .env.test   # fill in YC_API_KEY and YC_SECRET_KEY
//	go run ./examples/webhooks
//	go run ./examples/webhooks serve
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

	yellowcard "github.com/ambulando/yellowcard-sdk"
	"github.com/ambulando/yellowcard-sdk/internal/dotenv"
	"github.com/ambulando/yellowcard-sdk/shared"
	"github.com/ambulando/yellowcard-sdk/webhooks"
)

const (
	listenAddress = "localhost:8080"
	webhookPath   = "/webhooks/yellowcard"
)

func main() {
	arguments := os.Args[1:]
	switch {
	case len(arguments) == 0:
		manageRegistrations()
	case len(arguments) == 1 && arguments[0] == "serve":
		serve()
	default:
		fmt.Fprintln(os.Stderr, "usage: webhooks [serve]  (no argument: create, list, pause and delete a webhook registration; serve: run a verifying webhook handler)")
		os.Exit(2)
	}
}

// loadCredentials loads .env.test when present and returns YC_API_KEY and
// YC_SECRET_KEY. It returns an error when either is empty.
func loadCredentials() (apiKey, secretKey string, err error) {
	if err := dotenv.Load(".env.test"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", "", err
	}
	apiKey = os.Getenv("YC_API_KEY")
	secretKey = os.Getenv("YC_SECRET_KEY")
	if apiKey == "" || secretKey == "" {
		return "", "", errors.New("YC_API_KEY and YC_SECRET_KEY must be set: copy .env.test.example to .env.test and fill them in, or export them")
	}
	return apiKey, secretKey, nil
}

// sandboxClient builds a sandbox Client from the credentials loadCredentials
// returns.
func sandboxClient() (*yellowcard.Client, error) {
	apiKey, secretKey, err := loadCredentials()
	if err != nil {
		return nil, err
	}
	return yellowcard.New(apiKey, secretKey, yellowcard.WithSandbox())
}

// manageRegistrations creates, lists, pauses and deletes one webhook. When
// the list or the pause fails it still deletes the webhook before exiting.
func manageRegistrations() {
	client, err := sandboxClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	created := createWebhook(ctx, client)
	stepErr := listWebhooks(ctx, client)
	if stepErr == nil {
		stepErr = pauseWebhook(ctx, client, created.ID)
	}
	if err := errors.Join(stepErr, deleteWebhook(ctx, client, created.ID)); err != nil {
		log.Fatal(err)
	}
}

// createWebhook registers an active webhook for complete events on a unique
// example.com URL, which is never printed.
func createWebhook(ctx context.Context, client *yellowcard.Client) *webhooks.Registration {
	created, err := client.Webhooks.Create(ctx, webhooks.CreateParams{
		URL:    "https://example.com/yellowcard-sdk/example-" + rand.Text(),
		State:  "complete",
		Active: new(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Create ==")
	printRegistration(*created)
	return created
}

func listWebhooks(ctx context.Context, client *yellowcard.Client) error {
	registrations, err := client.Webhooks.List(ctx)
	if err != nil {
		return fmt.Errorf("list webhooks: %w", err)
	}
	fmt.Println("== List ==")
	for _, registration := range registrations {
		printRegistration(registration)
	}
	fmt.Printf("registrations=%d\n", len(registrations))
	return nil
}

// pauseWebhook sets only active to false, so the URL and state stay as they
// were.
func pauseWebhook(ctx context.Context, client *yellowcard.Client, id string) error {
	updated, err := client.Webhooks.Update(ctx, webhooks.UpdateParams{ID: id, Active: new(false)})
	if err != nil {
		return fmt.Errorf("pause webhook %s: %w", id, err)
	}
	fmt.Println("== Update (pause) ==")
	printRegistration(*updated)
	return nil
}

func deleteWebhook(ctx context.Context, client *yellowcard.Client, id string) error {
	if err := client.Webhooks.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete webhook %s: %w", id, err)
	}
	fmt.Println("== Delete ==")
	fmt.Printf("id=%s\n", id)
	return nil
}

func printRegistration(registration webhooks.Registration) {
	fmt.Printf("id=%s state=%q active=%t\n", registration.ID, registration.State, registration.Active)
}

// serve runs a verifying webhook handler on localhost:8080 until it fails.
func serve() {
	apiKey, secretKey, err := loadCredentials()
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(webhookPath, webhooks.WebhookHandler(webhooks.StaticSecret(apiKey, secretKey), logEvent))
	server := &http.Server{
		Addr:              listenAddress,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	fmt.Printf("Listening on http://%s%s\n", listenAddress, webhookPath)
	log.Fatal(server.ListenAndServe())
}

// logEvent logs one line per verified delivery. It never logs the API key or
// the raw payload.
func logEvent(ctx context.Context, event *webhooks.WebhookEvent) error {
	line := fmt.Sprintf("event=%s family=%s id=%s sequenceId=%s status=%s",
		event.Event, eventFamily(event.Event), event.ID, event.SequenceID, event.Status)
	if event.ErrorCode != "" {
		line += " errorCode=" + event.ErrorCode
	}
	log.Print(line)
	return nil
}

func eventFamily(eventType shared.EventType) string {
	switch {
	case eventType.IsSend():
		return "send"
	case eventType.IsReceive():
		return "receive"
	case eventType.IsCustody():
		return "custody"
	default:
		return "other"
	}
}
