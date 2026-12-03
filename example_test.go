package lettermint_test

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/mail"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	lettermint "github.com/lettermint/lettermint-laravel-go"
)

// Install the package in bootstrap/app.go, and add mailers that send
// through other routes.
func ExampleNew() {
	_ = laravel.Options{
		Packages: []laravel.Package{
			lettermint.New(func(cfg *lettermint.Config) {
				cfg.Mailers = map[string]string{"marketing": "broadcast"}
			}),
		},
	}
}

// Send one email with a tag, metadata and an idempotency key of your own.
func ExampleOptions() {
	var ctx context.Context // A handler's r, or a job's ctx.

	_ = mail.To(mail.Addr("jane@example.com")).Send(ctx, mail.Message{
		Subject: "Your invoice",
		View:    "mails.invoice",
		Options: []mail.TransportOption{lettermint.Options{
			Tag:            "invoices",
			Metadata:       map[string]string{"invoice_id": "42"},
			IdempotencyKey: "invoice-42",
		}},
	})
}

// Call the Team API from a handler.
func ExampleClient() {
	_ = func(r *web.Request) *web.Response {
		client, err := lettermint.Client(r)
		if err != nil {
			return web.Fail(err)
		}
		domains, err := client.Domains.List(r, nil)
		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(domains)
	}
}

// Listen for webhook events in bootstrap/app.go.
func ExampleMessageHardBounced() {
	recordBounce := func(ctx context.Context, e lettermint.MessageHardBounced) error {
		var data struct {
			Recipient string `json:"recipient"`
		}
		if err := e.DecodeData(&data); err != nil {
			return err
		}
		slog.InfoContext(ctx, "hard bounce", "recipient", data.Recipient)

		return nil
	}

	_ = laravel.Options{
		Listeners: []laravel.Listener{laravel.Listen(recordBounce)},
	}
}

// Serve the webhook on a route of your own, behind your own middleware, and
// turn off the package's route with LETTERMINT_WEBHOOK_ENABLED=false.
func ExampleLettermint_HandleWebhook() {
	_ = func(route *routing.Router) {
		route.Post("/webhooks/email", func(r *web.Request) *web.Response {
			return lettermint.From(r).HandleWebhook(r)
		})
	}
}
