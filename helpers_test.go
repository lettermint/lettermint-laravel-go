package lettermint_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	lettermint "github.com/lettermint/lettermint-laravel-go"
)

const (
	projectToken = "lm_project123"
	teamToken    = "lm_team_team123"
	secret       = "whsec_test_secret"
	sendURL      = "https://api.lettermint.co/v1/send"
)

// newApp returns a test application with the package installed, its
// environment set to env, and the sender set to Acme <hello@acme.test>.
func newApp(t testing.TB, env map[string]string, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return newAppWith(t, env, nil, with...)
}

// newAppWith is newApp with configure passed to lettermint.New.
func newAppWith(t testing.TB, env map[string]string, configure func(cfg *lettermint.Config), with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	vars := map[string]string{"MAIL_FROM_ADDRESS": "hello@acme.test", "MAIL_FROM_NAME": "Acme"}
	maps.Copy(vars, env)

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{lettermint.New(configure)},
	}, append([]laraveltest.Option{laraveltest.Env(vars)}, with...)...)
}

// mailApp returns a test application with both tokens and the webhook
// secret set.
func mailApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return newApp(t, map[string]string{
		"LETTERMINT_PROJECT_TOKEN":  projectToken,
		"LETTERMINT_TEAM_TOKEN":     teamToken,
		"LETTERMINT_WEBHOOK_SECRET": secret,
	}, with...)
}

// accepted is Lettermint's answer to an email it accepted.
func accepted() httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"message_id": "msg_123", "status": "pending"})
}

// payload decodes the JSON body of a request.
func payload(t testing.TB, req *httpclienttest.Request) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(req.Body, &body); err != nil {
		t.Fatalf("the request body isn't JSON: %v", err)
	}

	return body
}

// sign returns the signature and delivery headers of body, signed with
// secret now.
func sign(secret, body string) (signature, delivery string) {
	at := time.Now().Unix()
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = fmt.Fprintf(mac, "%d.%s", at, body)

	return fmt.Sprintf("t=%d,v1=%s", at, hex.EncodeToString(mac.Sum(nil))), strconv.FormatInt(at, 10)
}

// isPermanent reports whether the queue fails a job with err for good.
func isPermanent(err error) bool {
	permanent, ok := errors.AsType[interface {
		error
		Permanent() bool
	}](err)

	return ok && permanent.Permanent()
}
