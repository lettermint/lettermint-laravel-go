package lettermint

import (
	"context"
	"errors"
	"net/http"

	sdk "github.com/lettermint/lettermint-go/v3"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// Lettermint is the package. Install it with laravel.Options.Packages:
//
//	Packages: []laravel.Package{lettermint.New()},
type Lettermint struct {
	configure []func(cfg *Config)

	cfg     Config
	client  *sdk.Client
	webhook *sdk.Webhook
}

// New returns the package. Each configure function changes the settings
// that the package read from the environment:
//
//	lettermint.New(func(cfg *lettermint.Config) {
//		cfg.Mailers = map[string]string{"marketing": "broadcast"}
//	})
func New(configure ...func(cfg *Config)) *Lettermint {
	return &Lettermint{configure: configure}
}

// Register installs the package in an application. It reads the settings,
// then adds:
//
//   - the lettermint mailer, and a mailer for each entry of Config.Mailers;
//   - the package as a service, which [From] and [Client] return;
//   - the webhook endpoint, unless LETTERMINT_WEBHOOK_ENABLED is false.
//
// A setting that can't work, such as a token with a line break or a base URL
// that isn't one, stops the application from starting.
func (l *Lettermint) Register(app *laravel.Registrar) error {
	cfg := ConfigFromEnv(app.Env())
	for _, change := range l.configure {
		if change != nil {
			change(&cfg)
		}
	}
	if err := cfg.check(); err != nil {
		return err
	}

	l.cfg, l.client, l.webhook = cfg, nil, nil
	if cfg.ProjectToken != "" || cfg.TeamToken != "" {
		client, err := newClient(cfg)
		if err != nil {
			return err
		}
		l.client = client
	}
	if cfg.Webhooks.Secret != "" {
		webhook, err := sdk.NewWebhook(cfg.Webhooks.Secret, sdk.WithTolerance(cfg.Webhooks.Tolerance))
		if err != nil {
			return err
		}
		l.webhook = webhook
	}

	app.Services(l)
	app.Mailer(Mailer, l.transport(cfg.Route))
	for name, route := range cfg.Mailers {
		app.Mailer(name, l.transport(route))
	}
	if cfg.Webhooks.Enabled {
		app.Bare(func(route *routing.Router, _ *config.Config) {
			route.Post(cfg.Webhooks.Path(), l.HandleWebhook).Name("lettermint.webhook")
		})
	}

	return nil
}

// transport returns a mailer's transport, which sends through route.
func (l *Lettermint) transport(route string) *Transport {
	transport := &Transport{Route: route}
	if l.cfg.ProjectToken != "" {
		transport.Client = l.client
	}

	return transport
}

// From returns the package that ctx's application installed. It panics when
// ctx doesn't carry an application, or the application didn't install the
// package.
func From(ctx context.Context) *Lettermint {
	return laravel.ServicesOf[*Lettermint](ctx)
}

// Client returns the Lettermint client of ctx's application. Its Emails
// part uses the project token, and every other part the team token:
//
//	client, err := lettermint.Client(r)
//	if err != nil {
//		return web.Fail(err)
//	}
//	domains, err := client.Domains.List(r, nil)
//
// Pass the client a context that carries the application, such as r or a
// job's ctx: it sends its requests with the application's HTTP client.
// Client returns an error when neither token is set, and panics as [From]
// does.
func Client(ctx context.Context) (*sdk.Client, error) {
	return From(ctx).Client()
}

// Client returns the Lettermint client, or an error when neither token is
// set. See the package function [Client].
func (l *Lettermint) Client() (*sdk.Client, error) {
	if l.client == nil {
		return nil, errors.New("lettermint: there's no Lettermint token: set LETTERMINT_PROJECT_TOKEN, LETTERMINT_TEAM_TOKEN or both")
	}

	return l.client, nil
}

// Config returns the settings that the package read when the application
// started.
func (l *Lettermint) Config() Config {
	return l.cfg
}

// newClient returns a client that sends its requests with Laravel's HTTP
// client.
func newClient(cfg Config) (*sdk.Client, error) {
	options := []sdk.Option{
		sdk.WithBaseURL(cfg.BaseURL),
		sdk.WithTimeout(cfg.Timeout),
		sdk.WithHTTPClient(&http.Client{Transport: laravelTransport{}}),
	}
	if cfg.ProjectToken != "" {
		options = append(options, sdk.WithSendingToken(cfg.ProjectToken))
	}
	if cfg.TeamToken != "" {
		options = append(options, sdk.WithTeamToken(cfg.TeamToken))
	}

	return sdk.New(options...)
}
