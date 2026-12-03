# Official Lettermint driver for Laravel for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/lettermint/lettermint-laravel-go.svg)](https://pkg.go.dev/github.com/lettermint/lettermint-laravel-go)
[![GitHub Tests](https://img.shields.io/github/actions/workflow/status/lettermint/lettermint-laravel-go/ci.yml?branch=main&label=tests&style=flat-square)](https://github.com/lettermint/lettermint-laravel-go/actions?query=workflow%3ACI+branch%3Amain)
[![Join our Discord server](https://img.shields.io/discord/1305510095588819035?logo=discord&logoColor=eee&label=Discord&labelColor=464ce5&color=0D0E28&cacheSeconds=43200)](https://lettermint.co/r/discord)

Send email from [Laravel for Go](https://laravel.com/go/docs) through [Lettermint](https://lettermint.co), use the Lettermint API, and receive verified webhook events. The package builds on the official [Lettermint Go SDK](https://github.com/lettermint/lettermint-go), and sends its requests with Laravel's HTTP client.

## Requirements

- Go 1.27 or later
- Laravel for Go (`go.laravel.com`) 0.1.1 or later

## Installation

```bash
go get github.com/lettermint/lettermint-laravel-go
```

List the package in `bootstrap/app.go`:

```go
package bootstrap

import (
	lettermint "github.com/lettermint/lettermint-laravel-go"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{lettermint.New()},
		// ...
	}
}
```

The package reads its settings from the environment, adds a `lettermint` mailer, registers the Lettermint client, and adds the webhook endpoint.

## Configuration

### Tokens

Lettermint has two kinds of API tokens. Add the ones you need to your `.env` file:

```ini
# Sends email: the lettermint mailer and the client's Emails
LETTERMINT_PROJECT_TOKEN=lm_...

# The Team API: domains, messages, projects, routes, webhooks, ...
LETTERMINT_TEAM_TOKEN=lm_team_...
```

| Variable | Token | Used by |
| --- | --- | --- |
| `LETTERMINT_PROJECT_TOKEN` | Project sending token, from your project settings | The mailers and the client's `Emails` |
| `LETTERMINT_TEAM_TOKEN` | Team API token | Every other part of the client |

Set one token or both. Each part uses its own token and never falls back to the other one: with only a project token you can send email, and a Team API call returns a `*lettermint.ConfigError` from the SDK that names the missing token, before any request is made.

A token that can't be sent in a header, or a `LETTERMINT_BASE_URL` that isn't a URL, stops the application from starting, so you find out when you deploy.

### Request timeout

Requests time out after 15 seconds. The timeout covers the whole request, including reading the response. Change it in your `.env` file, in seconds:

```ini
LETTERMINT_TIMEOUT=30
```

### Changing the configuration in code

`lettermint.New` takes functions that change the settings after the package has read the environment:

```go
Packages: []laravel.Package{
	lettermint.New(func(cfg *lettermint.Config) {
		cfg.Timeout = 30 * time.Second
	}),
},
```

## Sending email

### Set up the mailer

The package adds a mailer named `lettermint`. Make it the default in your `.env` file:

```ini
MAIL_MAILER=lettermint
```

Laravel mail works as usual:

```go
err := mail.To(user).Send(r, mails.Welcome{})
```

Queued email (`Queue`) is sent the same way.

### Routes

To send through a specific Lettermint route, set `LETTERMINT_ROUTE_ID`:

```ini
LETTERMINT_ROUTE_ID=transactional
```

To add mailers that send through other routes, name each mailer and its route in `Config.Mailers`:

```go
lettermint.New(func(cfg *lettermint.Config) {
	cfg.Mailers = map[string]string{
		"marketing":     "broadcast",
		"transactional": "transactional",
	}
})
```

```go
err := mail.Use("marketing").To(user).Queue(r, mails.Newsletter{})
err = mail.Use("transactional").To(user).Send(r, mails.Receipt{Order: order})
```

A mailer with an empty route sends through the project's default route. A mailer of your own with the same name as one of these wins.

### Idempotency

An idempotency key makes retries safe: Lettermint processes a key once, so a retried request does not send the email twice.

The mailer sends the email's ID as its idempotency key. Laravel gives each email an ID that stays the same across a queued email's retries, so a retry after a timeout never sends the email twice, and two different emails never share a key.

To send a key of your own, add it with `lettermint.Options`:

```go
mail.Message{
	Subject: "Your order has shipped",
	View:    "mails.shipped",
	Options: []mail.TransportOption{lettermint.Options{
		IdempotencyKey: fmt.Sprintf("order-%d-shipped", order.ID),
	}},
}
```

### Tags and metadata

Name/value tags use the message's `Tags`. Metadata, the single plain tag and a per-email route use `lettermint.Options`:

```go
mail.Message{
	Subject: "Your order has shipped",
	View:    "mails.shipped",
	Tags:    map[string]string{"campaign": "shipping", "environment": "production"},
	Options: []mail.TransportOption{lettermint.Options{
		Metadata: map[string]string{"order_id": "1234", "tracking_number": "1Z999"},
		Tag:      "transactional",
		Route:    "transactional",
	}},
}
```

Tag names have 1 to 32 characters and values 1 to 64 characters, both from `A-Z`, `a-z`, `0-9`, `_` and `-`. Names are case-sensitive, must be unique and must not start with `__lettermint`. An email can have up to 20 name/value tags, or 19 when it also has a plain tag. The SDK checks these rules before the request is sent.

Metadata is stored with the message and included in webhook payloads; it is not added to the email's headers. Other mailers ignore `lettermint.Options`.

### Headers and attachments

Custom headers (`Headers`), attachments (`Attachments`) and inline images (`Inline`, referenced with `cid:`) are sent as they are. URL attachments are downloaded before the email is sent. All of an email's attachments together may hold up to 25 MiB.

### Errors

When Lettermint rejects an email, the send returns a `*mail.RejectedError` that wraps the SDK's error, so `errors.AsType` finds both. The SDK's error has the HTTP status, the API's error code and its field errors:

```go
import sdk "github.com/lettermint/lettermint-go/v3"

err := mail.To(user).Send(r, mails.Welcome{})
if validation, ok := errors.AsType[*sdk.ValidationError](err); ok {
	log.Println(validation.Errors)
}
if rejected, ok := errors.AsType[*mail.RejectedError](err); ok {
	log.Println("Lettermint answered", rejected.Status)
}
```

A queued email that Lettermint rejects with a 4xx status other than 408, 409 or 429 fails without another attempt, because sending it again can't change the outcome, and so does an email the SDK refuses before sending it, such as one with an invalid tag. Rate limits, server errors, timeouts and connection failures are retried.

See the [Go SDK README](https://github.com/lettermint/lettermint-go#errors) for every error type.

## Using the Lettermint client

The package builds one `*lettermint.Client` from your settings. It holds no message state, so the same client serves every request and queue worker. Get it with `lettermint.Client`, from a context that carries your application, such as a handler's `r` or a job's `ctx`:

```go
import (
	lettermint "github.com/lettermint/lettermint-laravel-go"
	sdk "github.com/lettermint/lettermint-go/v3"
)

func SendInvoice(r *web.Request) *web.Response {
	client, err := lettermint.Client(r)
	if err != nil {
		return web.Fail(err)
	}

	sent, err := client.Emails.Compose().
		From("billing@acme.com").
		To("jane@example.com").
		Subject("Your invoice").
		HTML("<p>Your invoice is attached.</p>").
		Send(r, sdk.WithIdempotencyKey("invoice-1234"))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message_id": sent.MessageID})
}
```

`lettermint.Client` returns an error when neither token is set.

### Team API

With `LETTERMINT_TEAM_TOKEN` set:

```go
client, err := lettermint.Client(r)
if err != nil {
	return web.Fail(err)
}

domains, err := client.Domains.List(r, nil)
team, err := client.Team.Retrieve(r, nil)
```

The [Go SDK README](https://github.com/lettermint/lettermint-go) documents every part of the client, the email builder, batch sending, scheduling, pagination and the response types. This package is named `lettermint` too, so import the SDK under another name, such as `sdk`.

### Laravel's HTTP client

The client sends its requests with Laravel's HTTP client from the context you pass it, without its timeout, retries or redirects, which the SDK handles. Its requests show in your traces and logs, and `httpclienttest` fakes them in tests. Pass the client a context that carries your application: like Laravel's own helpers, it panics on one that doesn't.

## Webhooks

The package receives Lettermint webhooks, verifies their signature with the Go SDK, and dispatches an event for each delivery.

### Configuration

Add the webhook's signing secret, including its `whsec_` prefix, to your `.env` file:

```ini
LETTERMINT_WEBHOOK_SECRET=whsec_...
```

Optionally change the route prefix and the timestamp tolerance (in seconds):

```ini
LETTERMINT_WEBHOOK_PREFIX=lettermint
LETTERMINT_WEBHOOK_TOLERANCE=300
```

### Webhook endpoint

The package adds this endpoint as a bare route, without a prefix or the web group's session and CSRF middleware:

```text
POST /{prefix}/webhook
```

By default this is `POST /lettermint/webhook`, named `lettermint.webhook`. Add its URL to the webhook in your Lettermint dashboard.

Every request must carry the `X-Lettermint-Signature` and `X-Lettermint-Delivery` headers that Lettermint sends, and the raw body exactly as it was sent. If a proxy sits in front of your application, make sure it forwards both headers and does not change the body. A request that fails verification gets a `401` response whose `reason` says why, for example `signature_mismatch` or `timestamp_out_of_tolerance`, and no event is dispatched.

### Custom webhook routes

To add the endpoint yourself, turn off the package's route:

```ini
LETTERMINT_WEBHOOK_ENABLED=false
```

Then route a path of your own to the package's handler, in a group without CSRF protection:

```go
// routes/api.go
route.Post("/hooks/lettermint", func(r *web.Request) *web.Response {
	return lettermint.From(r).HandleWebhook(r)
})
```

In a handler of your own, `lettermint.From(r).Verify(r)` returns the verified payload, and `lettermint.Dispatch(r, *payload)` dispatches its events.

### Handling webhook events

Listen to the events you need:

```go
// listeners/lettermint.go
package listeners

import (
	"context"
	"log/slog"

	lettermint "github.com/lettermint/lettermint-laravel-go"
)

func LogDelivery(ctx context.Context, e lettermint.MessageDelivered) error {
	slog.InfoContext(ctx, "email delivered", "delivery", e.ID)

	return nil
}

func DisableRecipient(ctx context.Context, e lettermint.MessageHardBounced) error {
	// A permanent bounce: consider disabling the recipient.
	var bounce struct {
		MessageID string `json:"message_id"`
		Recipient string `json:"recipient"`
	}
	if err := e.DecodeData(&bounce); err != nil {
		return err
	}
	slog.WarnContext(ctx, "hard bounce", "message_id", bounce.MessageID, "recipient", bounce.Recipient)

	return nil
}
```

Register them in `bootstrap/app.go`:

```go
Listeners: []laravel.Listener{
	laravel.Listen(listeners.LogDelivery),
	laravel.Listen(listeners.DisableRecipient),
},
```

The endpoint answers `200` once every listener has run. When a listener returns an error, the endpoint answers `500`, and Lettermint delivers the webhook again later. A queued listener runs later on a worker instead, so the endpoint answers right away.

### Available events

| Event type | Webhook type | Description |
| --- | --- | --- |
| `MessageCreated` | `message.created` | Message accepted for processing |
| `MessageSent` | `message.sent` | Message sent to the recipient's server |
| `MessageDelivered` | `message.delivered` | Message delivered |
| `MessageHardBounced` | `message.hard_bounced` | Permanent delivery failure |
| `MessageSoftBounced` | `message.soft_bounced` | Temporary delivery failure |
| `MessageSpamComplaint` | `message.spam_complaint` | Recipient reported spam |
| `MessageFailed` | `message.failed` | Processing failure |
| `MessageSuppressed` | `message.suppressed` | Message suppressed |
| `MessagePolicyRejected` | `message.policy_rejected` | Rejected by the sending policy |
| `MessageUnsubscribed` | `message.unsubscribed` | Recipient unsubscribed |
| `MessageOpened` | `message.opened` | Recipient opened the email |
| `MessageClicked` | `message.clicked` | Recipient clicked a link |
| `MessageInbound` | `message.inbound` | Inbound email received |
| `InboundRejected` | `inbound.rejected` | Inbound email permanently rejected during SMTP, so no `message.inbound` follows |
| `MessageAutoReplied` | `message.auto_replied` | An automatic reply was received |
| `MessageScheduled` | `message.scheduled` | A message was scheduled |
| `MessageRescheduled` | `message.rescheduled` | A message's schedule changed |
| `MessageCanceled` | `message.canceled` | A scheduled message was canceled |
| `MessageReleased` | `message.released` | A scheduled message was released |
| `SuppressionAdded` | `suppression.added` | Suppression entry added |
| `SuppressionRemoved` | `suppression.removed` | Suppression entry removed |
| `WebhookTest` | `webhook.test` | Test event from the dashboard |

### Event structure

Each event embeds the verified `WebhookPayload` from the SDK:

```go
e.ID        // The delivery ID
e.Event     // "message.delivered"
e.Timestamp // ISO 8601
e.Data      // The event's data as raw JSON: decode it with e.DecodeData(&v)
e.Raw       // The verified request body
```

### Unknown event types

When Lettermint sends an event type that your version of the package does not know yet, the delivery is still acknowledged with a `200` response, and an `UnknownWebhookEventReceived` event is dispatched with the verified payload, whose `Event` names the type. Update the package to receive a typed event instead.

### Listening to all events

After its typed event (or `UnknownWebhookEventReceived`), every delivery also dispatches `WebhookReceived`, so one listener receives all of them:

```go
func LogWebhook(ctx context.Context, e lettermint.WebhookReceived) error {
	slog.InfoContext(ctx, "webhook received", "type", e.Event, "delivery", e.ID)

	return nil
}
```

## Testing your application

Lettermint requests go through Laravel's HTTP client, so fake them like any other request:

```go
func TestSendsTheWelcomeEmail(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"MAIL_MAILER":              "lettermint",
		"LETTERMINT_PROJECT_TOKEN": "lm_test",
	}))
	http := httpclienttest.New(client).
		PreventStrayRequests().
		Respond("https://api.lettermint.co/v1/send", httpclienttest.JSON(map[string]any{"message_id": "msg_123", "status": "pending"}))

	if err := mail.To(mail.Addr("jane@example.com")).Send(client.Context(), mails.Welcome{}); err != nil {
		t.Fatal(err)
	}

	http.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Data()["subject"] == "Welcome"
	})
}
```

Use `mailtest.New` when the test doesn't need to see the request at all, and `eventtest.New` to check the events a webhook dispatches.

## Development

```bash
gofmt -l .
go vet ./...
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Security Vulnerabilities

Please review [our security policy](../../security/policy) on how to report security vulnerabilities.

## Credits

- [Bjarn Bronsveld](https://github.com/bjarn)
- [All Contributors](../../contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
