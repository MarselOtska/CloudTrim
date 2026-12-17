package main

import (
	"context"
	"errors"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"testing"
	"time"
)

type fake struct{ pages []*ec2.DescribeVolumesOutput }

func (f *fake) DescribeVolumes(ctx context.Context, in *ec2.DescribeVolumesInput, opts ...func(*ec2.Options)) (*ec2.DescribeVolumesOutput, error) {
	if len(f.pages) == 0 {
		return nil, errors.New("access denied")
	}
	p := f.pages[0]
	f.pages = f.pages[1:]
	return p, nil
}
func TestPartial(t *testing.T) {
	now := time.Now().UTC()
	v := types.Volume{VolumeId: aws.String("a"), VolumeType: "gp3", CreateTime: aws.Time(now.AddDate(0, 0, -31)), Size: aws.Int32(100), State: "available"}
	protected := v
	protected.VolumeId = aws.String("b")
	protected.Tags = []types.Tag{{Key: aws.String("Protected")}}
	unknown := v
	unknown.VolumeId = aws.String("c")
	unknown.VolumeType = "gp2"
	client := func(region string) ec2.DescribeVolumesAPIClient {
		if region == "denied" {
			return &fake{}
		}
		return &fake{[]*ec2.DescribeVolumesOutput{{Volumes: []types.Volume{v, protected}, NextToken: aws.String("page2")}, {Volumes: []types.Volume{v, unknown}}}}
	}
	r := scan(context.Background(), "id", now, []string{"eu", "denied", "eu"}, client, Price{"eu", "gp3", now, 8})
	if !r.Partial || len(r.Missed) != 1 || r.Unknown != 1 || r.KnownUSDCents != 800 || len(r.Findings) != 2 {
		t.Fatal(r)
	}
	r = scan(context.Background(), "id", now, []string{"eu"}, client, Price{"eu", "gp3", now.AddDate(0, 0, -32), 8})
	if r.Unknown != 2 || r.KnownUSDCents != 0 {
		t.Fatal(r)
	}
}
func TestStorage(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires temporary PostgreSQL")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	sql, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err = pool.Exec(ctx, string(sql)); err != nil {
			t.Fatal(err)
		}
	}
	r := Report{ID: time.Now().String(), ObservedAt: time.Now(), KnownUSDCents: 800}
	for i := 0; i < 2; i++ {
		ok, err := save(ctx, pool, "fixture", r)
		if err != nil || ok != (i == 0) {
			t.Fatal(ok, err)
		}
		r.KnownUSDCents = 0
	}
	var cents int
	if err = pool.QueryRow(ctx, "select (report->>'KnownUSDCents')::int from cloudtrim_scans where account_id='fixture' and scan_id=$1", r.ID).Scan(&cents); err != nil || cents != 800 {
		t.Fatal(cents, err)
	}
}
