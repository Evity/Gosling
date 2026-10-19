package connectors

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"GList/internal/domain/platform"
)

func TestS3SignatureMatchesAWSBucketListingVector(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://examplebucket.s3.amazonaws.com/?prefix=J&max-keys=2", nil)
	if err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)
	signV4At(req, "AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", "us-east-1", "s3", stamp)
	const signature = "34b48302e7b5fa45bde8084f4b7868a86f0a534bc59db6670ed5711ef69dc6f7"
	if !strings.HasSuffix(req.Header.Get("Authorization"), "Signature="+signature) {
		t.Fatalf("signature does not match published AWS vector: %s", req.Header.Get("Authorization"))
	}
}

func TestS3SignatureMatchesIndependentDerivation(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://bucket.s3.us-east-1.amazonaws.com?list-type=2&max-keys=10", nil)
	if err != nil {
		t.Fatal(err)
	}
	signV4(req, "access", "secret", "us-east-1", "s3")
	stamp := req.Header.Get("x-amz-date")
	day := stamp[:8]
	payload := fmt.Sprintf("%x", sha256.Sum256(nil))
	canonical := "GET\n/\nlist-type=2&max-keys=10\nhost:bucket.s3.us-east-1.amazonaws.com\nx-amz-content-sha256:" + payload + "\nx-amz-date:" + stamp + "\n\nhost;x-amz-content-sha256;x-amz-date\n" + payload
	scope := day + "/us-east-1/s3/aws4_request"
	derive := func(key []byte, value string) []byte {
		mac := hmac.New(sha256.New, key)
		mac.Write([]byte(value))
		return mac.Sum(nil)
	}
	key := []byte("AWS4secret")
	for _, value := range []string{day, "us-east-1", "s3", "aws4_request"} {
		key = derive(key, value)
	}
	toSign := "AWS4-HMAC-SHA256\n" + stamp + "\n" + scope + "\n" + fmt.Sprintf("%x", sha256.Sum256([]byte(canonical)))
	want := "AWS4-HMAC-SHA256 Credential=access/" + scope + ", SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=" + fmt.Sprintf("%x", derive(key, toSign))
	if got := req.Header.Get("Authorization"); got != want {
		t.Fatalf("signature does not match independent derivation: got %s want %s", got, want)
	}
}

func TestR2ListsConfiguredBucket(t *testing.T) {
	client := &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "account.r2.cloudflarestorage.com" || req.URL.Path != "/learning-bucket" {
			t.Errorf("wrong R2 bucket URL: %s", req.URL)
		}
		if !strings.Contains(req.Header.Get("Authorization"), "/auto/s3/aws4_request") {
			t.Error("R2 signature must use auto region")
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`<ListBucketResult><Contents><Key>lesson.txt</Key></Contents></ListBucketResult>`))}, nil
	})}
	values := map[string]string{cloudflareAccountEnv: "account", r2BucketEnv: "learning-bucket", r2AccessEnv: "access", r2SecretEnv: "secret"}
	result, err := New(Options{HTTPClient: client, LookupEnv: func(key string) string { return values[key] }}).Execute(context.Background(), platform.ActionRequest{Provider: "r2", Action: objectsAction, Mode: platform.Live})
	if err != nil || len(result.Items) != 1 || result.Items[0].ID != "lesson.txt" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}
