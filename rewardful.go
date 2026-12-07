// Package rewardful is a Rewardful API client for Laravel for Go: affiliates, affiliate links,
// referrals and commissions.
package rewardful

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from REWARDFUL_* env vars.
type Config struct {
	// APIKey (REWARDFUL_API_KEY) is the API secret, sent as the basic-auth user.
	APIKey string
	// BaseURL (REWARDFUL_BASE_URL), default https://api.getrewardful.com/v1.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.getrewardful.com/v1"}
}

// ErrMissingAffiliateID is returned, before sending anything, for an empty affiliate id.
var ErrMissingAffiliateID = errors.New("Affiliate ID is required.")

// APIError is a call Rewardful refused: its message or error (else the raw body), the HTTP status
// and the decoded body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads REWARDFUL_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("REWARDFUL_API_KEY", "")
	cfg.BaseURL = env.String("REWARDFUL_BASE_URL", cfg.BaseURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any) (map[string]any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).BasicAuth(c.config.APIKey, "").AcceptJSON()
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		message, _ := data["message"].(string)
		if message == "" {
			message, _ = data["error"].(string)
		}
		if message == "" {
			message = res.Text()
		}
		if message == "" {
			message = fmt.Sprintf("Rewardful API request failed with status %d.", res.Status)
		}
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

// Get sends a GET to any path.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (map[string]any, error) {
	return c.send(ctx, http.MethodGet, path, query, nil)
}

// Post sends a POST with a JSON body.
func (c *Client) Post(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPost, path, nil, body)
}

// Put sends a PUT with a JSON body.
func (c *Client) Put(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPut, path, nil, body)
}

// some is the pairs whose value is not empty.
func some(pairs ...string) url.Values {
	values := url.Values{}
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			values.Set(pairs[i], pairs[i+1])
		}
	}
	return values
}

func (c *Client) Affiliates(ctx context.Context, page int) (map[string]any, error) {
	return c.Get(ctx, "/affiliates", url.Values{"page": {strconv.Itoa(page)}})
}

func (c *Client) Affiliate(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/affiliates/"+id, nil)
}

func (c *Client) AffiliateByEmail(ctx context.Context, email string) (map[string]any, error) {
	return c.Get(ctx, "/affiliates", url.Values{"email": {email}})
}

// UpdateAffiliate updates first_name, last_name, email, paypal_email, ...
func (c *Client) UpdateAffiliate(ctx context.Context, id string, data map[string]any) (map[string]any, error) {
	return c.Put(ctx, "/affiliates/"+id, data)
}

// CreateAffiliateLink creates a link for an affiliate, with an optional custom token and landing
// URL (empty = not sent).
func (c *Client) CreateAffiliateLink(ctx context.Context, affiliateID, token, landingURL string) (map[string]any, error) {
	if affiliateID == "" {
		return nil, ErrMissingAffiliateID
	}
	body := map[string]any{}
	for k, v := range some("token", token, "url", landingURL) {
		body[k] = v[0]
	}
	return c.Post(ctx, "/affiliates/"+affiliateID+"/links", body)
}

// Referrals lists referrals, of one affiliate when affiliateID is not empty.
func (c *Client) Referrals(ctx context.Context, affiliateID string) (map[string]any, error) {
	return c.Get(ctx, "/referrals", some("affiliate_id", affiliateID))
}

// Referral returns the referral of a Stripe customer.
func (c *Client) Referral(ctx context.Context, stripeCustomerID string) (map[string]any, error) {
	return c.Get(ctx, "/referrals", url.Values{"stripe_customer_id": {stripeCustomerID}})
}

// Commissions lists commissions, of one affiliate when affiliateID is not empty.
func (c *Client) Commissions(ctx context.Context, affiliateID string) (map[string]any, error) {
	return c.Get(ctx, "/commissions", some("affiliate_id", affiliateID))
}

func (c *Client) Commission(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/commissions/"+id, nil)
}
