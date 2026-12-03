package lettermint

import (
	"errors"
	"io"
	"net/http"

	sdk "github.com/lettermint/lettermint-go/v3"
	"go.laravel.com/web"
)

// ErrNoWebhookSecret is the error of a delivery to an application without
// LETTERMINT_WEBHOOK_SECRET.
var ErrNoWebhookSecret = errors.New("lettermint: the webhook has no signing secret: set LETTERMINT_WEBHOOK_SECRET")

// HandleWebhook answers a webhook delivery. The package routes POST
// /lettermint/webhook to it. It answers:
//
//   - 200 {"status":"ok"} once it has dispatched the delivery's events;
//   - 401 {"error":"Invalid signature","reason":"..."} when the delivery
//     doesn't verify, without dispatching anything;
//   - 500 when LETTERMINT_WEBHOOK_SECRET isn't set, or a listener returns an
//     error, so Lettermint delivers the webhook again later.
func (l *Lettermint) HandleWebhook(r *web.Request) *web.Response {
	payload, err := l.Verify(r)
	if verification, ok := errors.AsType[*sdk.WebhookVerificationError](err); ok {
		return web.JSON(map[string]string{
			"error":  "Invalid signature",
			"reason": string(verification.Reason),
		}).WithStatus(http.StatusUnauthorized)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := Dispatch(r, *payload); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"status": "ok"})
}

// Verify verifies r as a webhook delivery with the signing secret, and
// returns its payload. A delivery that doesn't verify is a
// *lettermint.WebhookVerificationError from the SDK, with the reason.
// Without a signing secret, Verify returns [ErrNoWebhookSecret].
func (l *Lettermint) Verify(r *web.Request) (*sdk.WebhookPayload, error) {
	if l.webhook == nil {
		return nil, ErrNoWebhookSecret
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, sdk.DefaultWebhookMaxBodyBytes+1))
	if err != nil {
		return nil, err
	}

	return l.webhook.Verify(body, r.Header)
}
