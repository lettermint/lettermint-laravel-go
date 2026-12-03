package lettermint_test

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	sdk "github.com/lettermint/lettermint-go/v3"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"

	lettermint "github.com/lettermint/lettermint-laravel-go"
)

func TestSendsAnEmailThroughTheLettermintAPI(t *testing.T) {
	client := mailApp(t)
	fake := httpclienttest.New(client).PreventStrayRequests().Respond(sendURL, accepted())

	err := mail.Use("lettermint").To(mail.Addr("jane@example.com")).Send(client.Context(), mail.Message{
		Subject: "Welcome to Acme",
		HTML:    "<p>Thanks for signing up.</p>",
		Text:    "Thanks for signing up.",
	})
	if err != nil {
		t.Fatal(err)
	}

	fake.AssertSentCount(1)
	req := fake.Sent()[0]
	if req.Method != http.MethodPost || req.Header.Get("X-Lettermint-Token") != projectToken || req.Header.Get("Authorization") != "" {
		t.Errorf("got %s with headers %v", req.Method, req.Header)
	}
	if req.Header.Get("Idempotency-Key") == "" {
		t.Error("the request has no Idempotency-Key")
	}
	want := map[string]any{
		"from":    `"Acme" <hello@acme.test>`,
		"to":      []any{"jane@example.com"},
		"subject": "Welcome to Acme",
		"html":    "<p>Thanks for signing up.</p>",
		"text":    "Thanks for signing up.",
	}
	if diff := cmp.Diff(want, payload(t, req)); diff != "" {
		t.Errorf("payload (-want +got):\n%s", diff)
	}
}

func TestEachEmailHasItsOwnIdempotencyKey(t *testing.T) {
	client := mailApp(t)
	fake := httpclienttest.New(client).PreventStrayRequests().Respond(sendURL, accepted())

	for range 2 {
		if err := mail.Use("lettermint").To(mail.Addr("jane@example.com")).Send(client.Context(), mail.Message{Subject: "Hi", Text: "Hello"}); err != nil {
			t.Fatal(err)
		}
	}

	sent := fake.Sent()
	first, second := sent[0].Header.Get("Idempotency-Key"), sent[1].Header.Get("Idempotency-Key")
	if first == "" || first == second {
		t.Errorf("got the keys %q and %q, want two different keys", first, second)
	}
}

func TestSendsEverySupportedField(t *testing.T) {
	client := mailApp(t)
	fake := httpclienttest.New(client).PreventStrayRequests().Respond(sendURL, accepted())

	err := mail.Use("lettermint").
		To(mail.Addr("jane@example.com"), mail.Addr("john@example.com", "John")).
		CC(mail.Addr("cc@example.com")).
		BCC(mail.Addr("bcc@example.com")).
		Send(client.Context(), mail.Message{
			From:        mail.Addr("billing@acme.test", "Acme Billing"),
			ReplyTo:     []mail.Address{mail.Addr("support@acme.test")},
			Subject:     "Your invoice",
			HTML:        `<img src="cid:logo"> Your invoice is attached.`,
			Headers:     map[string]string{"List-Unsubscribe": "<https://acme.test/unsubscribe>"},
			Tags:        map[string]string{"customer": "new", "campaign": "invoices"},
			Attachments: []mail.Attachment{mail.AttachData([]byte("%PDF-1.4"), "invoice.pdf")},
			Inline:      map[string]mail.Attachment{"logo": mail.AttachData([]byte("png"), "logo.png")},
			Options: []mail.TransportOption{lettermint.Options{
				IdempotencyKey: "invoice-42",
				Metadata:       map[string]string{"invoice_id": "42"},
				Tag:            "billing",
				Route:          "billing",
			}},
		})
	if err != nil {
		t.Fatal(err)
	}

	req := fake.Sent()[0]
	if key := req.Header.Get("Idempotency-Key"); key != "invoice-42" {
		t.Errorf("got the Idempotency-Key %q", key)
	}
	body := payload(t, req)
	delete(body, "text")
	want := map[string]any{
		"from":     `"Acme Billing" <billing@acme.test>`,
		"to":       []any{"jane@example.com", `"John" <john@example.com>`},
		"cc":       []any{"cc@example.com"},
		"bcc":      []any{"bcc@example.com"},
		"reply_to": []any{"support@acme.test"},
		"subject":  "Your invoice",
		"html":     `<img src="cid:logo"> Your invoice is attached.`,
		"headers":  map[string]any{"List-Unsubscribe": "<https://acme.test/unsubscribe>"},
		"tags": []any{
			map[string]any{"name": "campaign", "value": "invoices"},
			map[string]any{"name": "customer", "value": "new"},
		},
		"tag":      "billing",
		"metadata": map[string]any{"invoice_id": "42"},
		"route":    "billing",
		"attachments": []any{
			map[string]any{"filename": "invoice.pdf", "content": "JVBERi0xLjQ=", "content_type": "application/pdf"},
			map[string]any{"filename": "logo.png", "content": "cG5n", "content_type": "image/png", "content_id": "logo"},
		},
	}
	if diff := cmp.Diff(want, body); diff != "" {
		t.Errorf("payload (-want +got):\n%s", diff)
	}
}

func TestEachMailerSendsThroughItsRoute(t *testing.T) {
	client := newAppWith(t, map[string]string{
		"LETTERMINT_PROJECT_TOKEN": projectToken,
		"LETTERMINT_ROUTE_ID":      "transactional",
	}, func(cfg *lettermint.Config) {
		cfg.Mailers = map[string]string{"marketing": "broadcast", "plain": ""}
	})
	fake := httpclienttest.New(client).PreventStrayRequests().Respond(sendURL, accepted())

	for _, mailer := range []string{"lettermint", "marketing", "plain"} {
		if err := mail.Use(mailer).To(mail.Addr("jane@example.com")).Send(client.Context(), mail.Message{Subject: "Hi", Text: "Hello"}); err != nil {
			t.Fatalf("the %s mailer: %v", mailer, err)
		}
	}

	var routes []any
	for _, req := range fake.Sent() {
		routes = append(routes, payload(t, req)["route"])
	}
	if diff := cmp.Diff([]any{"transactional", "broadcast", nil}, routes); diff != "" {
		t.Errorf("routes (-want +got):\n%s", diff)
	}
}

func TestAQueuedEmailKeepsItsOptions(t *testing.T) {
	client := mailApp(t)
	fake := httpclienttest.New(client).PreventStrayRequests().Respond(sendURL, accepted())

	err := mail.Use("lettermint").To(mail.Addr("jane@example.com")).Queue(client.Context(), mail.Message{
		Subject: "Hi",
		Text:    "Hello",
		Options: []mail.TransportOption{lettermint.Options{Tag: "welcome", Route: "onboarding"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	fake.AssertSentCount(1)
	body := payload(t, fake.Sent()[0])
	if body["tag"] != "welcome" || body["route"] != "onboarding" {
		t.Errorf("got the tag %v and the route %v", body["tag"], body["route"])
	}
}

func TestARejectedEmailFailsForGood(t *testing.T) {
	client := mailApp(t)
	fake := httpclienttest.New(client).PreventStrayRequests().Respond(sendURL, httpclienttest.JSON(map[string]any{
		"message": "The to field is invalid.",
		"errors":  map[string]any{"to": []string{"The to field is invalid."}},
	}).WithStatus(http.StatusUnprocessableEntity))

	err := mail.Use("lettermint").To(mail.Addr("jane@example.com")).Send(client.Context(), mail.Message{Subject: "Hi", Text: "Hello"})

	rejected, ok := errors.AsType[*mail.RejectedError](err)
	if !ok || rejected.Status != http.StatusUnprocessableEntity || rejected.Provider != "Lettermint" {
		t.Fatalf("got %v, want a *mail.RejectedError with status 422", err)
	}
	if validation, ok := errors.AsType[*sdk.ValidationError](err); !ok || validation.Errors["to"][0] != "The to field is invalid." {
		t.Errorf("got %v, want a *lettermint.ValidationError with the field errors", err)
	}
	if !strings.Contains(err.Error(), "The to field is invalid.") {
		t.Errorf("the error doesn't show Lettermint's message: %v", err)
	}
	if !isPermanent(err) {
		t.Error("a 422 is tried again, want it to fail for good")
	}
	fake.AssertSentCount(1)
}

func TestARateLimitedEmailMayBeTriedAgain(t *testing.T) {
	client := mailApp(t)
	httpclienttest.New(client).PreventStrayRequests().Respond(sendURL, httpclienttest.JSON(map[string]any{"message": "Too Many Attempts."}).
		WithStatus(http.StatusTooManyRequests).
		WithHeader("Retry-After", "5"))

	err := mail.Use("lettermint").To(mail.Addr("jane@example.com")).Send(client.Context(), mail.Message{Subject: "Hi", Text: "Hello"})

	if _, ok := errors.AsType[*sdk.RateLimitError](err); !ok {
		t.Fatalf("got %v, want a *lettermint.RateLimitError", err)
	}
	if isPermanent(err) {
		t.Error("a 429 fails for good, want it tried again")
	}
}

func TestAConnectionFailureMayBeTriedAgain(t *testing.T) {
	client := mailApp(t)
	httpclienttest.New(client).PreventStrayRequests().Respond(sendURL, httpclienttest.FailedConnection())

	err := mail.Use("lettermint").To(mail.Addr("jane@example.com")).Send(client.Context(), mail.Message{Subject: "Hi", Text: "Hello"})

	if _, ok := errors.AsType[*sdk.ConnectionError](err); !ok {
		t.Fatalf("got %v, want a *lettermint.ConnectionError", err)
	}
	if isPermanent(err) {
		t.Error("a failed connection fails for good, want it tried again")
	}
}

func TestAnEmailTheSDKRefusesFailsForGood(t *testing.T) {
	client := mailApp(t)
	fake := httpclienttest.New(client).PreventStrayRequests()

	err := mail.Use("lettermint").To(mail.Addr("jane@example.com")).Send(client.Context(), mail.Message{
		Subject: "Hi",
		Text:    "Hello",
		// Lettermint takes tag names of up to 32 characters.
		Tags: map[string]string{strings.Repeat("a", 33): "x"},
	})

	if _, ok := errors.AsType[*sdk.ClientValidationError](err); !ok || !isPermanent(err) {
		t.Errorf("got %v, want a permanent *lettermint.ClientValidationError", err)
	}
	fake.AssertNothingSent()
}

func TestRefusesToSendWithoutAProjectToken(t *testing.T) {
	client := newApp(t, map[string]string{"LETTERMINT_TEAM_TOKEN": teamToken})
	fake := httpclienttest.New(client).PreventStrayRequests()

	err := mail.Use("lettermint").To(mail.Addr("jane@example.com")).Send(client.Context(), mail.Message{Subject: "Hi", Text: "Hello"})

	if err == nil || !strings.Contains(err.Error(), "LETTERMINT_PROJECT_TOKEN") {
		t.Errorf("got %v, want an error that names LETTERMINT_PROJECT_TOKEN", err)
	}
	fake.AssertNothingSent()
}

func TestTheDefaultMailerStaysTheSame(t *testing.T) {
	client := newApp(t, map[string]string{"LETTERMINT_PROJECT_TOKEN": projectToken})

	if mailer := config.From(client.Context()).Mail.Mailer; mailer != "log" {
		t.Errorf("got the default mailer %q, want log", mailer)
	}
}

func TestTheClientSendsWithLaravelsHTTPClient(t *testing.T) {
	client := mailApp(t)
	fake := httpclienttest.New(client).PreventStrayRequests().
		Respond("https://api.lettermint.co/v1/ping", httpclienttest.Text("pong"))

	lm, err := lettermint.Client(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	pong, err := lm.Ping(client.Context())
	if err != nil || pong != "pong" {
		t.Fatalf("got %q, %v", pong, err)
	}

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Header.Get("Authorization") == "Bearer "+teamToken && strings.HasPrefix(req.Header.Get("User-Agent"), "lettermint-go/")
	})
}

func TestTheClientNeedsAToken(t *testing.T) {
	client := newApp(t, nil)

	if _, err := lettermint.Client(client.Context()); err == nil || !strings.Contains(err.Error(), "LETTERMINT_TEAM_TOKEN") {
		t.Errorf("got %v, want an error that names the tokens", err)
	}
}

func TestASettingThatCantWorkStopsTheApplication(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"a token with a space":   {"LETTERMINT_PROJECT_TOKEN": "lm_project 123"},
		"a base URL without one": {"LETTERMINT_TEAM_TOKEN": teamToken, "LETTERMINT_BASE_URL": "api.lettermint.co"},
		"a timeout of no number": {"LETTERMINT_TIMEOUT": "soon"},
		"a timeout of zero":      {"LETTERMINT_TIMEOUT": "0"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := laravel.New(laravel.Options{
				Config:   laraveltest.Config(),
				Env:      config.NewEnv(env),
				Packages: []laravel.Package{lettermint.New()},
			})
			if err == nil {
				t.Error("the application started")
			}
		})
	}
}

func TestTheSettingsDontShowTheSecrets(t *testing.T) {
	cfg := lettermint.Config{ProjectToken: projectToken, TeamToken: teamToken, Webhooks: lettermint.WebhookConfig{Secret: secret}}

	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		shown := fmt.Sprintf(format, cfg)
		if slices.ContainsFunc([]string{projectToken, teamToken, secret}, func(s string) bool { return strings.Contains(shown, s) }) {
			t.Errorf("%s shows a secret: %s", format, shown)
		}
	}
}
