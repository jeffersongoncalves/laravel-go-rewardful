package rewardful_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-rewardful"
)

func client() *rewardful.Client {
	cfg := rewardful.DefaultConfig()
	cfg.APIKey = "secret"
	return rewardful.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{rewardful.New()}})
	http := httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"data": []any{}}))
	ctx := app.Context()
	r := client()

	for _, call := range []func() (map[string]any, error){
		func() (map[string]any, error) { return r.Affiliates(ctx, 2) },
		func() (map[string]any, error) { return r.Referrals(ctx, "") },
		func() (map[string]any, error) { return r.Commissions(ctx, "aff_1") },
		func() (map[string]any, error) { return r.CreateAffiliateLink(ctx, "aff_1", "ann", "") },
		func() (map[string]any, error) {
			return r.UpdateAffiliate(ctx, "aff_1", map[string]any{"first_name": "Ann"})
		},
	} {
		if _, err := call(); err != nil {
			t.Fatal(err)
		}
	}

	sent := http.Sent()
	if sent[0].URL != "https://api.getrewardful.com/v1/affiliates?page=2" || !sent[0].HasHeader("Authorization", "Basic c2VjcmV0Og==") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	if sent[1].URL != "https://api.getrewardful.com/v1/referrals" {
		t.Errorf("sent[1] = %s", sent[1].URL)
	}
	if sent[2].URL != "https://api.getrewardful.com/v1/commissions?affiliate_id=aff_1" {
		t.Errorf("sent[2] = %s", sent[2].URL)
	}
	link, _ := sent[3].JSON[map[string]any]()
	if !reflect.DeepEqual(link, map[string]any{"token": "ann"}) {
		t.Errorf("link = %v", link)
	}
	if sent[4].Method != "PUT" {
		t.Errorf("sent[4] = %s", sent[4].Method)
	}
}

func TestErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).
		Respond("*/affiliates/*", httpclienttest.JSON(map[string]any{"error": "Not found"}).WithStatus(404)).
		Respond("*", httpclienttest.Text("boom").WithStatus(500))
	ctx := app.Context()
	r := client()

	if _, err := r.CreateAffiliateLink(ctx, "", "", ""); !errors.Is(err, rewardful.ErrMissingAffiliateID) {
		t.Errorf("err = %v", err)
	}
	var api *rewardful.APIError
	if _, err := r.Affiliate(ctx, "nope"); !errors.As(err, &api) || api.Status != 404 || api.Message != "Not found" {
		t.Errorf("err = %v", err)
	}
	if _, err := r.Commission(ctx, "c1"); !errors.As(err, &api) || api.Status != 500 || api.Message != "boom" {
		t.Errorf("err = %v", err)
	}
}
