package main

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestSDKRetry(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("Action") != "DescribeVolumes" || r.Header.Get("Authorization") == "" {
			t.Error("expected signed volume request")
		}
		w.Header().Set("Content-Type", "text/xml")
		if calls.Add(1) == 1 {
			w.WriteHeader(503)
			fmt.Fprint(w, "<Response><Errors><Error><Code>ServiceUnavailable</Code></Error></Errors></Response>")
			return
		}
		fmt.Fprint(w, "<DescribeVolumesResponse><volumeSet><item><volumeId>vol-1</volumeId><size>100</size><status>available</status></item></volumeSet></DescribeVolumesResponse>")
	}))
	defer server.Close()
	client := ec2.New(ec2.Options{Region: "eu-central-1", Credentials: credentials.NewStaticCredentialsProvider("test", "test", ""), BaseEndpoint: aws.String(server.URL), RetryMaxAttempts: 3})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	volumes, err := inventory(ctx, client)
	if err != nil || calls.Load() != 2 || aws.ToInt32(volumes["vol-1"].Size) != 100 {
		t.Fatal(err, calls.Load())
	}
}
