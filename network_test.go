package lettermint_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	sdk "github.com/lettermint/lettermint-go/v3"
	"go.laravel.com/mail"
)

// TestSendsOverTheNetwork sends without a fake, so the request goes through
// Laravel's real HTTP client to a server the test starts.
func TestSendsOverTheNetwork(t *testing.T) {
	var got *http.Request
	var body []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/redirect/send" {
			http.Redirect(w, r, "/v1/send", http.StatusFound)
			return
		}
		got, body = r, must(io.ReadAll(r.Body))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"message_id":"msg_123","status":"pending"}`)
	}))
	t.Cleanup(server.Close)

	client := newApp(t, map[string]string{"LETTERMINT_PROJECT_TOKEN": projectToken, "LETTERMINT_BASE_URL": server.URL + "/v1"})
	if err := mail.Use("lettermint").To(mail.Addr("jane@example.com")).Send(client.Context(), mail.Message{Subject: "Hi", Text: "Hello"}); err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Header.Get("X-Lettermint-Token") != projectToken || got.Header.Get("Content-Type") != "application/json" || len(body) == 0 {
		t.Fatalf("the server got %v with %s", got, body)
	}

	redirected := newApp(t, map[string]string{"LETTERMINT_PROJECT_TOKEN": projectToken, "LETTERMINT_BASE_URL": server.URL + "/v1/redirect"})
	err := mail.Use("lettermint").To(mail.Addr("jane@example.com")).Send(redirected.Context(), mail.Message{Subject: "Hi", Text: "Hello"})
	if _, ok := errors.AsType[*sdk.RedirectError](err); !ok {
		t.Errorf("got %v, want a *lettermint.RedirectError", err)
	}
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}

	return value
}
