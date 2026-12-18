package main

import (
	"context"
	"encoding/json"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
	"github.com/aws/aws-sdk-go-v2/service/pricing/types"
	"math/big"
	"time"
)

// Only accept a single unambiguous, untiered storage dimension.
// One USD equals one million microdollars.
func microRate(raw, region, class string) int64 {
	var doc struct {
		Product struct {
			ProductFamily string
			Attributes    struct{ RegionCode, VolumeApiName string }
		}
		Terms struct {
			OnDemand map[string]struct {
				PriceDimensions map[string]struct {
					Unit, BeginRange, EndRange string
					PricePerUnit               map[string]string
				}
			}
		}
	}
	if json.Unmarshal([]byte(raw), &doc) != nil || doc.Product.ProductFamily != "Storage" || doc.Product.Attributes.RegionCode != region || doc.Product.Attributes.VolumeApiName != class || len(doc.Terms.OnDemand) != 1 {
		return 0
	}
	for _, term := range doc.Terms.OnDemand {
		if len(term.PriceDimensions) != 1 {
			return 0
		}
		for _, d := range term.PriceDimensions {
			if d.Unit != "GB-Mo" || d.BeginRange != "0" || d.EndRange != "Inf" {
				return 0
			}
			value, ok := new(big.Rat).SetString(d.PricePerUnit["USD"])
			if !ok {
				return 0
			}
			value.Mul(value, big.NewRat(1000000, 1))
			if value.IsInt() && value.Num().IsInt64() && value.Sign() > 0 && value.Num().Int64() <= 100000000 {
				return value.Num().Int64()
			}
		}
	}
	return 0
}
func catalog(ctx context.Context, cfg aws.Config, region, class string) int64 {
	cfg.Region = "us-east-1"
	filters := []types.Filter{}
	for k, v := range map[string]string{"regionCode": region, "volumeApiName": class, "productFamily": "Storage", "locationType": "AWS Region"} {
		filters = append(filters, types.Filter{Type: types.FilterTypeTermMatch, Field: aws.String(k), Value: aws.String(v)})
	}
	result, err := pricing.NewFromConfig(cfg).GetProducts(ctx, &pricing.GetProductsInput{ServiceCode: aws.String("AmazonEC2"), Filters: filters, MaxResults: aws.Int32(2)})
	if err != nil || result.NextToken != nil || len(result.PriceList) != 1 {
		return 0
	}
	return microRate(result.PriceList[0], region, class)
}
func applyCatalog(ctx context.Context, r *Report, lookup func(context.Context, string, string) int64) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cache := map[string]int64{}
	for i := range r.Findings {
		f := &r.Findings[i]
		if f.MonthlyUSDCents != nil {
			continue
		}
		key := f.Region + "/" + f.Class
		rate, found := cache[key]
		if !found {
			rate = lookup(ctx, f.Region, f.Class)
			cache[key] = rate
		}
		if rate <= 0 {
			continue
		}
		f.CatalogMicros = rate
		cents := (int64(f.GiB)*rate + 5000) / 10000
		f.MonthlyUSDCents = &cents
		r.KnownUSDCents += cents
		r.Unknown--
	}
	r.Partial = len(r.Missed) > 0 || r.Unknown > 0
}
