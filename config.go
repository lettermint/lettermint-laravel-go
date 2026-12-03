package lettermint

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	sdk "github.com/lettermint/lettermint-go/v3"
	"go.laravel.com/config"
)

// Mailer is the name of the mailer the package adds, which MAIL_MAILER
// selects.
const Mailer = "lettermint"

// DefaultTimeout is the timeout of a request to the Lettermint API when
// LETTERMINT_TIMEOUT isn't set.
const DefaultTimeout = 15 * time.Second

// Config is the package's settings. [Lettermint.Register] reads them from the
// environment, then applies the functions passed to [New].
type Config struct {
	// ProjectToken sends email: the mailers and the client's Emails use it.
	// LETTERMINT_PROJECT_TOKEN sets it.
	ProjectToken string
	// TeamToken calls the Team API: every part of the client except Emails
	// uses it. LETTERMINT_TEAM_TOKEN sets it.
	TeamToken string
	// BaseURL is the Lettermint API's base URL. LETTERMINT_BASE_URL sets it,
	// and it defaults to https://api.lettermint.co/v1.
	BaseURL string
	// Timeout limits each request to the Lettermint API. LETTERMINT_TIMEOUT
	// sets it in seconds, and it defaults to [DefaultTimeout].
	Timeout time.Duration
	// Route is the route that the lettermint mailer sends through, such as
	// "transactional". LETTERMINT_ROUTE_ID sets it. Empty uses the project's
	// default route.
	Route string
	// Mailers adds a mailer for each entry, which sends through the route
	// that the entry names. The key is the mailer's name, as in
	// mail.Use("marketing").
	Mailers map[string]string
	// Webhooks are the settings of the webhook endpoint.
	Webhooks WebhookConfig
}

// WebhookConfig is the settings of the webhook endpoint.
type WebhookConfig struct {
	// Enabled adds the endpoint. LETTERMINT_WEBHOOK_ENABLED sets it, and it
	// is on unless set.
	Enabled bool
	// Secret is the endpoint's signing secret (whsec_...), as Lettermint
	// shows it. LETTERMINT_WEBHOOK_SECRET sets it.
	Secret string
	// Prefix is the path in front of /webhook. LETTERMINT_WEBHOOK_PREFIX sets
	// it, and it defaults to "lettermint", so the endpoint is
	// /lettermint/webhook.
	Prefix string
	// Tolerance is how far the signed timestamp may be from the current time.
	// LETTERMINT_WEBHOOK_TOLERANCE sets it in seconds, and it defaults to 300.
	Tolerance time.Duration
}

// Path returns the endpoint's path, such as /lettermint/webhook.
func (w WebhookConfig) Path() string {
	prefix := strings.Trim(w.Prefix, "/")
	if prefix == "" {
		return "/webhook"
	}

	return "/" + prefix + "/webhook"
}

// ConfigFromEnv reads the settings from env, starting from their defaults.
// A value that doesn't parse, such as LETTERMINT_TIMEOUT=soon, is recorded
// on env, so the application refuses to start and names the variable.
func ConfigFromEnv(env *config.Env) Config {
	return Config{
		ProjectToken: env.String("LETTERMINT_PROJECT_TOKEN", ""),
		TeamToken:    env.String("LETTERMINT_TEAM_TOKEN", ""),
		BaseURL:      env.String("LETTERMINT_BASE_URL", sdk.DefaultBaseURL),
		Timeout:      env.Value("LETTERMINT_TIMEOUT", DefaultTimeout, seconds),
		Route:        env.String("LETTERMINT_ROUTE_ID", ""),
		Webhooks: WebhookConfig{
			Enabled:   env.Bool("LETTERMINT_WEBHOOK_ENABLED", true),
			Secret:    env.String("LETTERMINT_WEBHOOK_SECRET", ""),
			Prefix:    env.String("LETTERMINT_WEBHOOK_PREFIX", "lettermint"),
			Tolerance: env.Value("LETTERMINT_WEBHOOK_TOLERANCE", sdk.DefaultWebhookTolerance, seconds),
		},
	}
}

// seconds parses a number of seconds, such as 15 or 2.5.
func seconds(value string) (time.Duration, error) {
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || n < 0 || n > (1<<62)/float64(time.Second) {
		return 0, errors.New("isn't a number of seconds")
	}

	return time.Duration(n * float64(time.Second)), nil
}

// check reports a setting that can't work, so the application refuses to
// start.
func (c Config) check() error {
	if c.Timeout <= 0 {
		return errors.New("lettermint: the timeout must be positive: set LETTERMINT_TIMEOUT")
	}
	if c.Webhooks.Tolerance < 0 {
		return errors.New("lettermint: the webhook tolerance can't be negative: set LETTERMINT_WEBHOOK_TOLERANCE")
	}
	for name := range c.Mailers {
		if name == "" {
			return errors.New("lettermint: a mailer in Config.Mailers has no name")
		}
	}

	return nil
}

// String describes the settings without the tokens or the secret.
func (c Config) String() string {
	return fmt.Sprintf("lettermint.Config{ProjectToken:%s TeamToken:%s BaseURL:%s Timeout:%s Route:%q Mailers:%v Webhooks:%s}",
		shown(c.ProjectToken), shown(c.TeamToken), c.BaseURL, c.Timeout, c.Route, c.Mailers, c.Webhooks)
}

// GoString describes the settings without the tokens or the secret.
func (c Config) GoString() string { return c.String() }

// LogValue logs the settings without the tokens or the secret.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

// String describes the settings without the secret.
func (w WebhookConfig) String() string {
	return fmt.Sprintf("{Enabled:%t Secret:%s Prefix:%q Tolerance:%s}", w.Enabled, shown(w.Secret), w.Prefix, w.Tolerance)
}

// GoString describes the settings without the secret.
func (w WebhookConfig) GoString() string { return w.String() }

// LogValue logs the settings without the secret.
func (w WebhookConfig) LogValue() slog.Value { return slog.StringValue(w.String()) }

func shown(secret string) string {
	if secret == "" {
		return "[unset]"
	}

	return "[redacted]"
}
