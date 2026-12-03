package lettermint

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/httpclient"
)

// laravelTransport sends the SDK's requests with Laravel's HTTP client, from
// the application that each request's context carries. So the requests show
// in the application's traces and logs, and httpclienttest fakes answer
// them in tests.
//
// The SDK keeps its own timeout, redirect policy and error types: the
// transport sets no timeout or retries of its own, and returns redirects
// unfollowed.
type laravelTransport struct{}

func (laravelTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body []byte
	if req.Body != nil {
		data, err := io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return nil, err
		}
		body = data
	}

	client := httpclient.Timeout(0).CheckRedirect(func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	})
	for name, values := range req.Header {
		if name := http.CanonicalHeaderKey(name); name != "Content-Type" && name != "Content-Length" {
			client = client.Header(name, strings.Join(values, ", "))
		}
	}
	if body != nil {
		client = client.Body(body, req.Header.Get("Content-Type"))
	}

	res, err := client.Send(req.Context(), req.Method, req.URL.String())
	if err != nil {
		return nil, err
	}

	return &http.Response{
		Status:        fmt.Sprintf("%d %s", res.Status, http.StatusText(res.Status)),
		StatusCode:    res.Status,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        res.Header,
		Body:          io.NopCloser(bytes.NewReader(res.Body)),
		ContentLength: int64(len(res.Body)),
		Request:       req,
	}, nil
}
