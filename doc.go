// Package lettermint is the official [Lettermint] driver for [Laravel for Go]:
// send email through Lettermint, use the Lettermint API, and receive
// verified webhook events.
//
// The driver builds on the official [Lettermint Go SDK]. Its requests go
// through Laravel's HTTP client, so they show in your traces, and
// httpclienttest fakes them in tests.
//
// Install the package in bootstrap/app.go:
//
//	Packages: []laravel.Package{lettermint.New()},
//
// Then set MAIL_MAILER=lettermint and LETTERMINT_PROJECT_TOKEN, and send
// email as usual:
//
//	err := mail.To(user).Send(r, mails.Welcome{})
//
// The webhook endpoint dispatches an event for each verified delivery, such
// as [MessageDelivered], then [WebhookReceived]. Each event embeds the
// delivery's payload, whose DecodeData decodes its data:
//
//	func RecordBounce(ctx context.Context, e lettermint.MessageHardBounced) error {
//		var data struct {
//			Recipient string `json:"recipient"`
//		}
//		if err := e.DecodeData(&data); err != nil {
//			return err
//		}
//
//		// Stop emailing data.Recipient...
//		return nil
//	}
//
// The [README] is the guide.
//
// [Lettermint]: https://lettermint.co
// [Laravel for Go]: https://laravel.com/go/docs
// [Lettermint Go SDK]: https://pkg.go.dev/github.com/lettermint/lettermint-go/v3
// [README]: https://github.com/lettermint/lettermint-laravel-go#readme
package lettermint
