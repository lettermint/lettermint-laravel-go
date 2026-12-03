package lettermint

// Options are Lettermint's options for one email. List them in a message's
// Options:
//
//	mail.Message{
//		Subject: "Your invoice",
//		View:    "mails.invoice",
//		Options: []mail.TransportOption{lettermint.Options{
//			Tag:      "invoices",
//			Metadata: map[string]string{"invoice_id": "42"},
//		}},
//	}
//
// Only Lettermint's mailers read them; other mailers ignore them.
type Options struct {
	// IdempotencyKey replaces the email's ID as the Idempotency-Key, so
	// Lettermint sends the email once however often it's sent with the key.
	IdempotencyKey string `json:"idempotency_key,omitzero"`
	// Metadata is tracked with the email, and shows in its webhooks. It isn't
	// added to the email's headers.
	Metadata map[string]string `json:"metadata,omitzero"`
	// Tag categorizes the email, for filtering in Lettermint.
	Tag string `json:"tag,omitzero"`
	// Route sends the email through this route instead of the mailer's.
	Route string `json:"route,omitzero"`
}

// TransportOption returns "lettermint.options", so Options implements
// mail.TransportOption.
func (Options) TransportOption() string { return "lettermint.options" }
