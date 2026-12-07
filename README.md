![Laravel Go Rewardful](banners/laravel-go-rewardful.png)

# Laravel Go Rewardful

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-rewardful?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-rewardful/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-rewardful/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-rewardful/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-rewardful?style=flat-square)](LICENSE.md)

[Rewardful](https://developers.rewardful.com/rest-api-reference) API client for [Laravel for Go](https://go.laravel.com): affiliates, affiliate links, referrals and commissions.

Go port of [jeffersongoncalves/laravel-rewardful](https://github.com/jeffersongoncalves/laravel-rewardful).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-rewardful
```

```go
import rewardful "github.com/jeffersongoncalves/laravel-go-rewardful"

laravel.Options{
	Packages: []laravel.Package{rewardful.New()},
}
```

| Env | Default | |
|---|---|---|
| `REWARDFUL_API_KEY` | | API secret, sent as the basic-auth user |
| `REWARDFUL_BASE_URL` | `https://api.getrewardful.com/v1` | |

## Usage

```go
r := rewardful.From(ctx)

r.Affiliates(ctx, 1)
r.Affiliate(ctx, "aff_1")
r.AffiliateByEmail(ctx, "ann@example.com")
r.UpdateAffiliate(ctx, "aff_1", map[string]any{"paypal_email": "ann@example.com"})
r.CreateAffiliateLink(ctx, "aff_1", "ann", "https://acme.com/pricing") // token and URL optional

r.Referrals(ctx, "")      // all, or of one affiliate
r.Referral(ctx, "cus_1")  // by Stripe customer
r.Commissions(ctx, "aff_1")
r.Commission(ctx, "com_1")
```

Errors come back as `error`: `ErrMissingAffiliateID` (nothing sent), `*APIError` with Rewardful's message (or the raw body), status and body, or the HTTP error. `rewardful.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
