package lettermint_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	sdk "github.com/lettermint/lettermint-go/v3"
	laravel "go.laravel.com"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	lettermint "github.com/lettermint/lettermint-laravel-go"
)

const delivered = `{"id":"evt_1","event":"message.delivered","timestamp":"2026-12-01T10:00:00Z","data":{"message_id":"msg_123","recipient":"jane@example.com"}}`

// deliver posts body to path as Lettermint does, signed with secret.
func deliver(client *laraveltest.Client, path, body string) *webtest.Response {
	signature, delivery := sign(secret, body)

	return client.
		WithHeader(sdk.HeaderSignature, signature).
		WithHeader(sdk.HeaderDelivery, delivery).
		PostBody(path, "application/json", []byte(body))
}

func TestDispatchesTheTypedEventAndWebhookReceived(t *testing.T) {
	client := mailApp(t)
	events := eventtest.New(client)

	deliver(client, "/lettermint/webhook", delivered).
		AssertOK().
		AssertExactJSON(map[string]any{"status": "ok"})

	events.AssertDispatchedTimes[lettermint.MessageDelivered](1)
	events.AssertDispatched(func(e lettermint.MessageDelivered) bool {
		return e.ID == "evt_1" && e.Event == sdk.WebhookEventMessageDelivered && e.Timestamp == "2026-12-01T10:00:00Z"
	})
	events.AssertDispatched(func(e lettermint.WebhookReceived) bool { return e.ID == "evt_1" })
	events.AssertNotDispatched[lettermint.UnknownWebhookEventReceived]()
}

func TestDecodesTheDataIntoATypeOfYourOwn(t *testing.T) {
	client := mailApp(t)
	events := eventtest.New(client)

	deliver(client, "/lettermint/webhook", delivered).AssertOK()

	var data struct {
		MessageID string `json:"message_id"`
		Recipient string `json:"recipient"`
	}
	if err := events.Dispatched[lettermint.MessageDelivered]()[0].DecodeData(&data); err != nil {
		t.Fatal(err)
	}
	if data.MessageID != "msg_123" || data.Recipient != "jane@example.com" {
		t.Errorf("got %+v", data)
	}
}

func TestEveryKnownTypeHasAnEvent(t *testing.T) {
	client := mailApp(t)
	events := eventtest.New(client)

	for _, kind := range []sdk.WebhookEvent{
		sdk.WebhookEventMessageCreated, sdk.WebhookEventMessageSent, sdk.WebhookEventMessageDelivered,
		sdk.WebhookEventMessageHardBounced, sdk.WebhookEventMessageSoftBounced, sdk.WebhookEventMessageSpamComplaint,
		sdk.WebhookEventMessageFailed, sdk.WebhookEventMessageSuppressed, sdk.WebhookEventMessagePolicyRejected,
		sdk.WebhookEventMessageUnsubscribed, sdk.WebhookEventMessageOpened, sdk.WebhookEventMessageClicked,
		sdk.WebhookEventMessageInbound, sdk.WebhookEventMessageAutoReplied, sdk.WebhookEventMessageScheduled,
		sdk.WebhookEventMessageRescheduled, sdk.WebhookEventMessageCanceled, sdk.WebhookEventMessageReleased,
		sdk.WebhookEventInboundRejected, sdk.WebhookEventSuppressionAdded, sdk.WebhookEventSuppressionRemoved,
		sdk.WebhookEventWebhookTest,
	} {
		deliver(client, "/lettermint/webhook", `{"id":"evt","event":"`+string(kind)+`","data":{}}`).AssertOK()
	}

	events.AssertDispatchedTimes[lettermint.WebhookReceived](22)
	events.AssertNotDispatched[lettermint.UnknownWebhookEventReceived]()
	events.AssertDispatchedTimes[lettermint.MessageCreated](1)
	events.AssertDispatchedTimes[lettermint.SuppressionRemoved](1)
	events.AssertDispatchedTimes[lettermint.WebhookTest](1)
}

func TestAcknowledgesAnUnknownEventType(t *testing.T) {
	client := mailApp(t)
	events := eventtest.New(client)

	deliver(client, "/lettermint/webhook", `{"id":"evt_2","event":"message.some_new_event","data":{}}`).AssertOK()

	events.AssertDispatched(func(e lettermint.UnknownWebhookEventReceived) bool {
		return e.Event == "message.some_new_event"
	})
	events.AssertDispatchedTimes[lettermint.WebhookReceived](1)
	events.AssertNotDispatched[lettermint.MessageDelivered]()
}

func TestRejectsADeliveryWithAWrongSignature(t *testing.T) {
	client := mailApp(t)
	events := eventtest.New(client)
	signature, delivery := sign("whsec_wrong", delivered)

	client.
		WithHeader(sdk.HeaderSignature, signature).
		WithHeader(sdk.HeaderDelivery, delivery).
		PostBody("/lettermint/webhook", "application/json", []byte(delivered)).
		AssertStatus(http.StatusUnauthorized).
		AssertExactJSON(map[string]any{"error": "Invalid signature", "reason": "signature_mismatch"})

	events.AssertNothingDispatched()
}

func TestRejectsADeliveryWithoutHeaders(t *testing.T) {
	client := mailApp(t)
	events := eventtest.New(client)

	client.PostBody("/lettermint/webhook", "application/json", []byte(delivered)).
		AssertStatus(http.StatusUnauthorized).
		AssertJSONPath("reason", "signature_header_missing")

	events.AssertNothingDispatched()
}

var errDatabaseDown = errors.New("the database is down")

func TestAFailingListenerAnswers500SoLettermintTriesAgain(t *testing.T) {
	client := mailApp(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners, laravel.Listen(func(context.Context, lettermint.MessageHardBounced) error {
			return errDatabaseDown
		}))
	}))

	deliver(client, "/lettermint/webhook", `{"id":"evt_3","event":"message.hard_bounced","data":{"message_id":"msg_1"}}`).
		AssertStatus(http.StatusInternalServerError)
}

func TestFailsWithoutASigningSecret(t *testing.T) {
	client := newApp(t, nil)
	events := eventtest.New(client)

	deliver(client, "/lettermint/webhook", delivered).AssertStatus(http.StatusInternalServerError)

	events.AssertNothingDispatched()
}

func TestUsesTheConfiguredPrefix(t *testing.T) {
	client := newApp(t, map[string]string{
		"LETTERMINT_WEBHOOK_SECRET": secret,
		"LETTERMINT_WEBHOOK_PREFIX": "/hooks/",
	})
	eventtest.New(client)

	deliver(client, "/hooks/webhook", delivered).AssertOK()
	deliver(client, "/lettermint/webhook", delivered).AssertStatus(http.StatusNotFound)
}

func TestAddsNoRouteWhenDisabled(t *testing.T) {
	client := newApp(t, map[string]string{
		"LETTERMINT_WEBHOOK_SECRET":  secret,
		"LETTERMINT_WEBHOOK_ENABLED": "false",
	})

	deliver(client, "/lettermint/webhook", delivered).AssertStatus(http.StatusNotFound)
}
