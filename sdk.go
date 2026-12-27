package parinfinity

// Handwritten client on top of the generated code; not changed by regenerating.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultHost is the production API.
const DefaultHost = "https://api.par-infinity.com/api/v1"

var (
	// ErrConnectionFailed: the API could not be reached. The request was not sent, so it is safe to try again.
	ErrConnectionFailed = errors.New("could not connect to the API")
	// ErrResultUnknown: the connection broke or timed out after the request was sent, so the API may have
	// processed it. Check before repeating a send, a call or an order, or you can be charged twice.
	ErrResultUnknown = errors.New("no complete answer from the API; the request may have been processed")
	// ErrInvalidSignature: X-Signature-SHA256 does not match the response.
	ErrInvalidSignature = errors.New("the response signature is wrong: the response was changed on the way")
)

// singleItem matches GET paths for one item. The API answers an unknown ID with 200 and empty data.
var singleItem = regexp.MustCompile(`/(?:kyc/[^/]+|inbound/(?:countries|destinations|packages|orders|numbers|trunks)/[^/]+|whatsapp/(?:business|number|template|interactive)/[^/]+)/$`)

// Options of New. Zero values mean the defaults.
type Options struct {
	Host       string            // default DefaultHost
	Timeout    time.Duration     // per request, default 30 s
	MaxRetries int               // after 429 only, default 3; negative for none
	MaxWait    time.Duration     // longest wait for the rate limit, default 60 s; a longer one is returned as the 429
	Transport  http.RoundTripper // default http.DefaultTransport
}

// Client has all API areas: SMSAPI, AccountAPI, NumbersAPI, VoiceAPI, EmailAPI, WhatsAppAPI, RCSAPI, MediaAPI, FlowAPI, AIAPI.
type Client struct{ *APIClient }

// New makes a client for one API key (portal: System > API Keys).
func New(apiKey string, options *Options) (*Client, error) {
	o := Options{}
	if options != nil {
		o = *options
	}
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, errors.New("apiKey is required")
	}
	if o.Host == "" {
		o.Host = DefaultHost
	}
	if o.Timeout == 0 {
		o.Timeout = 30 * time.Second
	}
	if o.MaxRetries == 0 {
		o.MaxRetries = 3
	}
	if o.MaxWait == 0 {
		o.MaxWait = time.Minute
	}
	if o.Transport == nil {
		o.Transport = http.DefaultTransport
	}
	u, err := url.Parse(o.Host)
	if err != nil {
		return nil, err
	}
	if h := u.Hostname(); u.Scheme != "https" && h != "localhost" && h != "127.0.0.1" && h != "::1" {
		return nil, errors.New("host must start with https://, or the API key would be sent unencrypted")
	}
	cfg := NewConfiguration()
	cfg.UserAgent = "parinfinity-go/0.2.0"
	cfg.Servers = ServerConfigurations{{URL: strings.TrimRight(o.Host, "/")}}
	cfg.HTTPClient = &http.Client{
		Transport:     &transport{key: apiKey, options: o},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &Client{NewAPIClient(cfg)}, nil
}

// SendSMS sends one SMS: client.SendSMS(ctx, *parinfinity.NewSmsSend(to, message, bindName)).
func (c *Client) SendSMS(ctx context.Context, message SmsSend) (*SmsSendResponse, error) {
	r, _, err := c.SMSAPI.SendSMS(ctx).SmsSend(message).Execute()
	return r, err
}

// Balance returns the balance, overdraft and currency of the account.
func (c *Client) Balance(ctx context.Context) (*Balance, error) {
	r, _, err := c.AccountAPI.ClientBalance(ctx).Execute()
	return r, err
}

// ErrorInfo returns the HTTP status and the reason when the API refused the request (404: no item has this ID),
// or 0 when err is something else.
func ErrorInfo(err error) (status int, reason string) {
	var e *GenericOpenAPIError
	if !errors.As(err, &e) {
		return 0, ""
	}
	var answer struct {
		Error struct {
			Code    any
			Message string
			Reason  string
		}
	}
	status, _ = strconv.Atoi(strings.SplitN(e.Error(), " ", 2)[0])
	if json.Unmarshal(e.Body(), &answer) == nil {
		if code, ok := answer.Error.Code.(float64); ok && code != 0 {
			status = int(code)
		}
		if answer.Error.Reason != "" {
			return status, answer.Error.Reason
		}
		if answer.Error.Message != "" { // AI errors have only a message
			return status, answer.Error.Message
		}
	}
	return status, e.Error()
}

type transport struct {
	key     string
	options Options
}

func (t *transport) RoundTrip(original *http.Request) (*http.Response, error) {
	var body []byte
	if original.Body != nil {
		var err error
		body, err = io.ReadAll(original.Body)
		original.Body.Close()
		if err != nil {
			return nil, err
		}
	}
	for attempt := 0; ; attempt++ {
		response, content, err := t.once(original, body)
		if err != nil {
			return nil, err
		}
		// The API sends 429 before it processes anything, so a retry never repeats a send.
		if response.StatusCode == http.StatusTooManyRequests && attempt < t.options.MaxRetries {
			wait := time.Second << min(attempt, 10)
			if reset, err := strconv.Atoi(response.Header.Get("X-RateLimit-Reset")); err == nil && reset > 0 {
				wait = time.Duration(reset) * time.Second
			}
			if wait <= t.options.MaxWait {
				select {
				case <-time.After(wait):
					continue
				case <-original.Context().Done():
					return nil, original.Context().Err()
				}
			}
		}
		// Not every answer is signed: refused keys and streamed recordings are not.
		if sent := response.Header.Get("X-Signature-SHA256"); sent != "" {
			mac := hmac.New(sha256.New, []byte(t.key))
			mac.Write(content)
			if !hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(strings.ToLower(strings.TrimSpace(sent)))) {
				return nil, ErrInvalidSignature
			}
		}
		if original.Method == http.MethodGet && response.StatusCode == http.StatusOK && isEmptyItem(original.URL.Path, content) {
			response.StatusCode, response.Status = http.StatusNotFound, "404 Not Found"
			content = []byte(`{"error":{"code":404,"message":"Not Found","reason":"No item has this ID"}}`)
		}
		// An error page of a proxy is not JSON: keep its status readable for ErrorInfo.
		if response.StatusCode >= 300 && !json.Valid(content) {
			content = []byte(fmt.Sprintf(`{"error":{"code":%d,"message":"Error","reason":"The API answered with an error"}}`, response.StatusCode))
			response.Header.Set("Content-Type", "application/json")
		}
		response.Body = io.NopCloser(bytes.NewReader(content))
		response.ContentLength = int64(len(content))
		return response, nil
	}
}

func (t *transport) once(original *http.Request, body []byte) (*http.Response, []byte, error) {
	ctx, cancel := context.WithTimeout(original.Context(), t.options.Timeout)
	defer cancel()
	request := original.Clone(ctx)
	request.Header.Set("Authorization", t.key)
	request.GetBody = nil // without it net/http cannot send the body a second time by itself
	if body != nil {
		request.Body = io.NopCloser(bytes.NewReader(body))
		request.ContentLength = int64(len(body))
	}
	response, err := t.options.Transport.RoundTrip(request)
	if err != nil {
		var dns *net.DNSError
		var op *net.OpError
		if errors.As(err, &dns) || (errors.As(err, &op) && op.Op == "dial") {
			return nil, nil, fmt.Errorf("%w: %w", ErrConnectionFailed, err)
		}
		return nil, nil, fmt.Errorf("%w: %w", ErrResultUnknown, err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrResultUnknown, err)
	}
	return response, content, nil
}

func isEmptyItem(path string, content []byte) bool {
	if !singleItem.MatchString(path) || strings.HasSuffix(path, "/kyc/types/") || strings.HasSuffix(path, "/kyc/documents/") {
		return false
	}
	var answer struct{ Data json.RawMessage }
	if json.Unmarshal(content, &answer) != nil || answer.Data == nil {
		return false
	}
	var compact bytes.Buffer
	_ = json.Compact(&compact, answer.Data)
	s := compact.String()
	return s == "{}" || s == "[]" || s == "null"
}
