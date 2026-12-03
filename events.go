package lettermint

import (
	"context"

	sdk "github.com/lettermint/lettermint-go/v3"
	"go.laravel.com/event"
)

// MessageCreated is a message.created delivery: Lettermint accepted a
// message for processing.
type MessageCreated struct{ sdk.WebhookPayload }

// MessageSent is a message.sent delivery.
type MessageSent struct{ sdk.WebhookPayload }

// MessageDelivered is a message.delivered delivery.
type MessageDelivered struct{ sdk.WebhookPayload }

// MessageHardBounced is a message.hard_bounced delivery.
type MessageHardBounced struct{ sdk.WebhookPayload }

// MessageSoftBounced is a message.soft_bounced delivery.
type MessageSoftBounced struct{ sdk.WebhookPayload }

// MessageSpamComplaint is a message.spam_complaint delivery.
type MessageSpamComplaint struct{ sdk.WebhookPayload }

// MessageFailed is a message.failed delivery.
type MessageFailed struct{ sdk.WebhookPayload }

// MessageSuppressed is a message.suppressed delivery.
type MessageSuppressed struct{ sdk.WebhookPayload }

// MessagePolicyRejected is a message.policy_rejected delivery.
type MessagePolicyRejected struct{ sdk.WebhookPayload }

// MessageUnsubscribed is a message.unsubscribed delivery.
type MessageUnsubscribed struct{ sdk.WebhookPayload }

// MessageOpened is a message.opened delivery.
type MessageOpened struct{ sdk.WebhookPayload }

// MessageClicked is a message.clicked delivery.
type MessageClicked struct{ sdk.WebhookPayload }

// MessageInbound is a message.inbound delivery: a route received an email.
type MessageInbound struct{ sdk.WebhookPayload }

// MessageAutoReplied is a message.auto_replied delivery.
type MessageAutoReplied struct{ sdk.WebhookPayload }

// MessageScheduled is a message.scheduled delivery.
type MessageScheduled struct{ sdk.WebhookPayload }

// MessageRescheduled is a message.rescheduled delivery.
type MessageRescheduled struct{ sdk.WebhookPayload }

// MessageCanceled is a message.canceled delivery.
type MessageCanceled struct{ sdk.WebhookPayload }

// MessageReleased is a message.released delivery.
type MessageReleased struct{ sdk.WebhookPayload }

// InboundRejected is an inbound.rejected delivery.
type InboundRejected struct{ sdk.WebhookPayload }

// SuppressionAdded is a suppression.added delivery.
type SuppressionAdded struct{ sdk.WebhookPayload }

// SuppressionRemoved is a suppression.removed delivery.
type SuppressionRemoved struct{ sdk.WebhookPayload }

// WebhookTest is a webhook.test delivery, which Lettermint sends when you
// test the webhook.
type WebhookTest struct{ sdk.WebhookPayload }

// UnknownWebhookEventReceived is a delivery of a type that this version of
// the package doesn't know. Its Event names the type.
type UnknownWebhookEventReceived struct{ sdk.WebhookPayload }

// WebhookReceived is every verified delivery, dispatched after the event of
// its type.
type WebhookReceived struct{ sdk.WebhookPayload }

// Dispatch dispatches the events of a verified delivery: the event of its
// type, or UnknownWebhookEventReceived, then WebhookReceived. It returns the
// first error a listener returns, and then doesn't dispatch the rest. The
// webhook endpoint calls it, and so may a route of your own.
func Dispatch(ctx context.Context, payload sdk.WebhookPayload) error {
	if err := event.Dispatch(ctx, typed(payload)); err != nil {
		return err
	}

	return event.Dispatch(ctx, WebhookReceived{payload})
}

// typed returns the event of the delivery's type.
func typed(p sdk.WebhookPayload) any {
	switch p.Event {
	case sdk.WebhookEventMessageCreated:
		return MessageCreated{p}
	case sdk.WebhookEventMessageSent:
		return MessageSent{p}
	case sdk.WebhookEventMessageDelivered:
		return MessageDelivered{p}
	case sdk.WebhookEventMessageHardBounced:
		return MessageHardBounced{p}
	case sdk.WebhookEventMessageSoftBounced:
		return MessageSoftBounced{p}
	case sdk.WebhookEventMessageSpamComplaint:
		return MessageSpamComplaint{p}
	case sdk.WebhookEventMessageFailed:
		return MessageFailed{p}
	case sdk.WebhookEventMessageSuppressed:
		return MessageSuppressed{p}
	case sdk.WebhookEventMessagePolicyRejected:
		return MessagePolicyRejected{p}
	case sdk.WebhookEventMessageUnsubscribed:
		return MessageUnsubscribed{p}
	case sdk.WebhookEventMessageOpened:
		return MessageOpened{p}
	case sdk.WebhookEventMessageClicked:
		return MessageClicked{p}
	case sdk.WebhookEventMessageInbound:
		return MessageInbound{p}
	case sdk.WebhookEventMessageAutoReplied:
		return MessageAutoReplied{p}
	case sdk.WebhookEventMessageScheduled:
		return MessageScheduled{p}
	case sdk.WebhookEventMessageRescheduled:
		return MessageRescheduled{p}
	case sdk.WebhookEventMessageCanceled:
		return MessageCanceled{p}
	case sdk.WebhookEventMessageReleased:
		return MessageReleased{p}
	case sdk.WebhookEventInboundRejected:
		return InboundRejected{p}
	case sdk.WebhookEventSuppressionAdded:
		return SuppressionAdded{p}
	case sdk.WebhookEventSuppressionRemoved:
		return SuppressionRemoved{p}
	case sdk.WebhookEventWebhookTest:
		return WebhookTest{p}
	default:
		return UnknownWebhookEventReceived{p}
	}
}
