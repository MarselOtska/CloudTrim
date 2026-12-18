package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Event struct {
	ID string `json:"id"`
}

func save(ctx context.Context, pool *pgxpool.Pool, account string, r Report) (bool, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return false, err
	}
	tag, err := pool.Exec(ctx, `INSERT INTO cloudtrim_scans(account_id,scan_id,observed_at,report) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, account, r.ID, r.ObservedAt, b)
	return tag.RowsAffected() == 1, err
}
func run(ctx context.Context, event Event) (err error) {
	start := time.Now().UTC()
	ctx, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	if event.ID == "" {
		event.ID = rand.Text()
	}
	if !regexp.MustCompile("^[a-zA-Z0-9_-]{1,100}$").MatchString(event.ID) {
		return errors.New("invalid event ID")
	}
	var report Report
	var inserted bool
	defer func() {
		status := "complete"
		if report.Partial {
			status = "partial"
		}
		if !inserted {
			status = "duplicate"
		}
		if err != nil {
			status = "failed"
		}
		slog.Info("scan", "scan_id", event.ID, "status", status, "duration_ms", time.Since(start).Milliseconds(), "missed_regions", len(report.Missed), "unknown_prices", report.Unknown)
	}()
	regions := strings.Split(os.Getenv("SCAN_REGIONS"), ",")
	if len(regions) > 4 {
		return errors.New("too many regions")
	}
	for _, region := range regions {
		if !regexp.MustCompile("^[a-z]{2}-[a-z]+-[0-9]+$").MatchString(region) {
			return errors.New("invalid region")
		}
	}
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRetryMaxAttempts(3))
	if err != nil {
		return errors.New("AWS configuration unavailable")
	}
	caller, err := sts.NewFromConfig(cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	account := os.Getenv("SCAN_ACCOUNT")
	if err != nil || !regexp.MustCompile("^[0-9]{12}$").MatchString(account) || aws.ToString(caller.Account) != account {
		return errors.New("AWS account verification failed")
	}
	secret, err := secretsmanager.NewFromConfig(cfg).GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{SecretId: aws.String(os.Getenv("DATABASE_SECRET_ARN"))})
	if err != nil {
		return errors.New("database secret unavailable")
	}
	dsn := aws.ToString(secret.SecretString)
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme != "postgresql" || u.Query().Get("sslmode") != "verify-full" {
		return errors.New("verified database TLS required")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return errors.New("invalid database configuration")
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		return errors.New("database unavailable")
	}
	var rate Price
	if data := os.Getenv("SCAN_PRICE"); data != "" {
		if json.Unmarshal([]byte(data), &rate) != nil {
			return errors.New("invalid price")
		}
	}
	report = scan(ctx, event.ID, start, regions, func(region string) ec2.DescribeVolumesAPIClient {
		regional := cfg
		regional.Region = region
		return ec2.NewFromConfig(regional)
	}, rate)
	report.Rate = rate
	if os.Getenv("AWS_PRICE_LOOKUP") == "true" {
		applyCatalog(ctx, &report, func(ctx context.Context, region, class string) int64 { return catalog(ctx, cfg, region, class) })
	}
	inserted, err = save(ctx, pool, account, report)
	if err != nil {
		return errors.New("snapshot write failed")
	}
	return nil
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if os.Getenv("AWS_LAMBDA_RUNTIME_API") != "" {
		lambda.Start(run)
		return
	}
	if err := run(context.Background(), Event{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
