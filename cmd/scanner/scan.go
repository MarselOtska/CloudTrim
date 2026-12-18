package main

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type Finding struct {
	CatalogMicros         int64
	Region, Volume, Class string
	GiB                   int32
	CreatedAt             time.Time
	MonthlyUSDCents       *int64
}
type Report struct {
	Rate          Price
	ID            string
	ObservedAt    time.Time
	Missed        []string
	Findings      []Finding
	KnownUSDCents int64
	Unknown       int
	Partial       bool
}
type Price struct {
	Region, Class    string
	AsOf             time.Time
	CentsPerGiBMonth int64
}

func eligible(v types.Volume, now time.Time) bool {
	if v.State != types.VolumeStateAvailable || len(v.Attachments) > 0 || v.CreateTime == nil || v.CreateTime.After(now.AddDate(0, 0, -30)) || aws.ToInt32(v.Size) <= 0 || aws.ToString(v.VolumeId) == "" {
		return false
	}
	for _, t := range v.Tags {
		switch strings.ToLower(strings.TrimSpace(aws.ToString(t.Key))) {
		case "protected", "cloudtrim:protected", "aws:backup:source-resource":
			return false
		}
	}
	return true
}
func inventory(ctx context.Context, client ec2.DescribeVolumesAPIClient) (map[string]types.Volume, error) {
	pages := ec2.NewDescribeVolumesPaginator(client, &ec2.DescribeVolumesInput{MaxResults: aws.Int32(500)})
	volumes := map[string]types.Volume{}
	seen := map[string]bool{}
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		if token := aws.ToString(page.NextToken); token != "" {
			if seen[token] {
				return nil, errors.New("pagination cycle")
			}
			seen[token] = true
		}
		for _, v := range page.Volumes {
			volumes[aws.ToString(v.VolumeId)] = v
		}
	}
	return volumes, nil
}
func scan(ctx context.Context, id string, now time.Time, regions []string, client func(string) ec2.DescribeVolumesAPIClient, price Price) Report {
	r := Report{ID: id, ObservedAt: now, Findings: []Finding{}, Missed: []string{}}
	visited := map[string]bool{}
	for _, region := range regions {
		if visited[region] {
			continue
		}
		visited[region] = true
		child, cancel := context.WithTimeout(ctx, 25*time.Second)
		volumes, err := inventory(child, client(region))
		cancel()
		if err != nil {
			r.Missed = append(r.Missed, region)
			continue
		}
		for _, v := range volumes {
			if !eligible(v, now) {
				continue
			}
			f := Finding{Region: region, Volume: *v.VolumeId, Class: string(v.VolumeType), GiB: *v.Size, CreatedAt: v.CreateTime.UTC()}
			if price.Region == region && price.Class == f.Class && price.CentsPerGiBMonth > 0 && price.CentsPerGiBMonth <= 10000 && !price.AsOf.After(now) && now.Sub(price.AsOf) < 31*24*time.Hour {
				cents := int64(f.GiB) * price.CentsPerGiBMonth
				f.MonthlyUSDCents = &cents
				r.KnownUSDCents += cents
			} else {
				r.Unknown++
			}
			r.Findings = append(r.Findings, f)
		}
	}
	sort.Slice(r.Findings, func(i, j int) bool {
		a, b := r.Findings[i], r.Findings[j]
		if a.Region == b.Region {
			return a.Volume < b.Volume
		}
		return a.Region < b.Region
	})
	r.Partial = len(r.Missed) > 0 || r.Unknown > 0
	return r
}
