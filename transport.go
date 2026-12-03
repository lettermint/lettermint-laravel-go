package lettermint

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"slices"

	sdk "github.com/lettermint/lettermint-go/v3"
	"go.laravel.com/mail"
)

// Transport is a mail.Transport that sends email through the Lettermint
// API. The package adds one for each of its mailers, so applications rarely
// build one themselves.
type Transport struct {
	// Client sends the email. It needs a project token.
	Client *sdk.Client
	// Route is the route the email goes through, such as "transactional".
	// Empty uses the project's default route. [Options.Route] replaces it
	// for one email.
	Route string
}

// Send delivers email through Lettermint. The Idempotency-Key is the email's
// ID, which stays the same when a queue worker tries the email again, so
// Lettermint sends it once.
//
// A rejection by Lettermint is a *mail.RejectedError that wraps the SDK's
// error, such as *lettermint.ValidationError from the SDK. A 4xx other than
// 408, 409 and 429 fails a queued email without another try, and so does an
// email that the SDK refuses before sending.
func (t *Transport) Send(ctx context.Context, email *mail.Email) error {
	if t.Client == nil {
		return errors.New("lettermint: the mailer has no project token: set LETTERMINT_PROJECT_TOKEN")
	}
	options, _, err := email.Option[Options]()
	if err != nil {
		return err
	}
	message, err := request(ctx, email, cmp.Or(options.Route, t.Route), options)
	if err != nil {
		return err
	}

	_, err = t.Client.Emails.Send(ctx, message, sdk.WithIdempotencyKey(cmp.Or(options.IdempotencyKey, email.ID)))

	return rejection(err)
}

// request returns the email in the API's format.
func request(ctx context.Context, email *mail.Email, route string, options Options) (sdk.SendMailRequest, error) {
	message := sdk.SendMailRequest{
		From:     email.From.String(),
		To:       addresses(email.To),
		CC:       addresses(email.CC),
		BCC:      addresses(email.BCC),
		ReplyTo:  addresses(email.ReplyTo),
		Subject:  email.Subject,
		Headers:  email.Headers,
		Metadata: options.Metadata,
	}
	if email.HTML != "" {
		message.HTML = sdk.Value(email.HTML)
	}
	if email.Text != "" {
		message.Text = sdk.Value(email.Text)
	}
	if route != "" {
		message.Route = &route
	}
	if options.Tag != "" {
		message.Tag = sdk.Value(options.Tag)
	}
	for _, name := range slices.Sorted(maps.Keys(email.Tags)) {
		message.Tags = append(message.Tags, sdk.MessageTagInput{Name: name, Value: email.Tags[name]})
	}

	remaining := int64(mail.AttachmentLimit)
	for _, file := range email.Attachments {
		data, err := file.Read(ctx)
		if err != nil {
			return message, err
		}
		if remaining -= int64(len(data)); remaining < 0 {
			return message, permanent{fmt.Errorf("lettermint: the attachment %s takes the email's attachments over %d MiB", file.Name(), mail.AttachmentLimit>>20)}
		}
		attachment := sdk.MessageAttachmentInput{
			Filename: file.Name(),
			Content:  base64.StdEncoding.EncodeToString(data),
		}
		if contentType := file.ContentType(); contentType != "" {
			attachment.ContentType = sdk.Value(contentType)
		}
		if id := file.ContentID(); id != "" {
			attachment.ContentID = sdk.Value(id)
		}
		message.Attachments = append(message.Attachments, attachment)
	}

	return message, nil
}

func addresses(list []mail.Address) []string {
	if len(list) == 0 {
		return nil
	}
	formatted := make([]string, len(list))
	for i, address := range list {
		formatted[i] = address.String()
	}

	return formatted
}

// rejection returns err so that the queue tells a rejection that can't
// change from one that may pass on another try.
func rejection(err error) error {
	if err == nil {
		return nil
	}
	if apiErr, ok := errors.AsType[*sdk.APIError](err); ok {
		return &mail.RejectedError{Provider: "Lettermint", Status: apiErr.Status, Err: err}
	}
	if unexpected, ok := errors.AsType[*sdk.UnexpectedResponseError](err); ok && unexpected.Status != 0 {
		return &mail.RejectedError{Provider: "Lettermint", Status: unexpected.Status, Err: err}
	}
	_, invalid := errors.AsType[*sdk.ClientValidationError](err)
	_, misconfigured := errors.AsType[*sdk.ConfigError](err)
	if invalid || misconfigured {
		return permanent{err}
	}

	return err
}

// permanent is an error that fails a queued email without another try,
// since trying again can't succeed.
type permanent struct{ error }

func (e permanent) Unwrap() error { return e.error }

// Permanent reports true.
func (permanent) Permanent() bool { return true }
