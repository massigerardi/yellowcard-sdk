// Package webhooks covers the Webhooks section of the YellowCard Payments API
// docs. It handles incoming webhook deliveries: WebhookHandler is an
// http.Handler that verifies, parses and passes on each delivery, and
// VerifyWebhookSignature and ParseWebhookEvent are the steps it is built from.
// It sends no request and needs no yellowcard.Client.
package webhooks
