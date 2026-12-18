package main

import (
	"context"
	"testing"
)

func TestFractionalCatalog(t *testing.T) {
	raw := `{"product":{"productFamily":"Storage","attributes":{"regionCode":"eu-central-1","volumeApiName":"gp3"}},"terms":{"OnDemand":{"sku":{"priceDimensions":{"rate":{"unit":"GB-Mo","beginRange":"0","endRange":"Inf","pricePerUnit":{"USD":"0.0952000000"}}}}}}}`
	if microRate(raw, "other", "gp3") != 0 || microRate(raw, "eu-central-1", "gp3") != 95200 {
		t.Fatal("price mismatch")
	}
	r := Report{Unknown: 2, Findings: []Finding{{GiB: 50}, {GiB: 100}}}
	calls := 0
	applyCatalog(context.Background(), &r, func(context.Context, string, string) int64 { calls++; return 95200 })
	if r.Partial || r.KnownUSDCents != 1428 || calls != 1 {
		t.Fatal(r, calls)
	}
}
