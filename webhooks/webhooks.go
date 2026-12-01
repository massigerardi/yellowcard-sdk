// Package webhooks covers the Webhooks section of the YellowCard Payments API
// docs. For now it verifies and parses incoming webhook deliveries
// (VerifyWebhookSignature, then ParseWebhookEvent); it sends no request and
// needs no yellowcard.Client.
package webhooks
