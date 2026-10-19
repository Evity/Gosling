package connectors

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/xml"
	"net/http"
	"net/url"
	"strings"
	"time"

	"GList/internal/domain/platform"
)

func (r *Registry) objects(ctx context.Context, request platform.ActionRequest) (platform.ActionResult, error) {
	prefix, region, bucket, access, secret, endpoint := "", r.lookup("AWS_REGION"), r.lookup("AWS_S3_BUCKET"), r.lookup("AWS_ACCESS_KEY_ID"), r.lookup("AWS_SECRET_ACCESS_KEY"), ""
	if request.Provider == "r2" {
		region, bucket, access, secret = "auto", r.lookup(r2BucketEnv), r.lookup(r2AccessEnv), r.lookup(r2SecretEnv)
		endpoint = "https://" + r.lookup(cloudflareAccountEnv) + ".r2.cloudflarestorage.com/" + url.PathEscape(bucket)
	}
	if bucket == "" || region == "" || access == "" || secret == "" {
		return platform.ActionResult{}, platform.ErrNotConfigured
	}
	if endpoint == "" {
		endpoint = "https://" + bucket + ".s3." + region + ".amazonaws.com"
	}
	uri := endpoint + "?list-type=2&max-keys=10"
	if prefix != "" {
		uri += "&prefix=" + url.QueryEscape(prefix)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return platform.ActionResult{}, platform.ErrInvalidInput
	}
	signV4(req, access, secret, region, "s3")
	payload, _, err := r.request(ctx, req.Method, req.URL.String(), map[string]string{authorizationHeader: req.Header.Get(authorizationHeader), "x-amz-date": req.Header.Get("x-amz-date"), "x-amz-content-sha256": req.Header.Get("x-amz-content-sha256")}, nil)
	if err != nil {
		return platform.ActionResult{}, err
	}
	var response struct {
		Contents []struct {
			Key  string `xml:"Key"`
			ETag string `xml:"ETag"`
		} `xml:"Contents"`
	}
	if err := xml.Unmarshal(payload, &response); err != nil {
		return platform.ActionResult{}, platform.ErrUpstream
	}
	result := platform.ActionResult{Summary: request.Provider + " objects"}
	for _, item := range response.Contents {
		result.Items = append(result.Items, platform.Item{ID: item.Key, Title: item.Key, Subtitle: item.ETag})
	}
	return result, nil
}

func signV4(req *http.Request, access, secret, region, service string) {
	signV4At(req, access, secret, region, service, time.Now().UTC())
}

func signV4At(req *http.Request, access, secret, region, service string, now time.Time) {
	stamp, day := now.Format("20060102T150405Z"), now.Format("20060102")
	payload := sha256.Sum256(nil)
	hash := hex(payload[:])
	req.Header.Set("x-amz-date", stamp)
	req.Header.Set("x-amz-content-sha256", hash)
	host := req.URL.Host
	uri := req.URL.EscapedPath()
	if uri == "" {
		uri = "/"
	}
	query := strings.ReplaceAll(req.URL.Query().Encode(), "+", "%20")
	canonical := req.Method + "\n" + uri + "\n" + query + "\nhost:" + host + "\nx-amz-content-sha256:" + hash + "\nx-amz-date:" + stamp + "\n\nhost;x-amz-content-sha256;x-amz-date\n" + hash
	scope := day + "/" + region + "/" + service + "/aws4_request"
	key := hmac256([]byte("AWS4"+secret), day)
	key = hmac256(key, region)
	key = hmac256(key, service)
	key = hmac256(key, "aws4_request")
	canonicalHash := sha256.Sum256([]byte(canonical))
	signature := hex(hmac256(key, "AWS4-HMAC-SHA256\n"+stamp+"\n"+scope+"\n"+hex(canonicalHash[:])))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+access+"/"+scope+", SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature="+signature)
}
func hmac256(key []byte, value string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(value))
	return m.Sum(nil)
}
func hex(value []byte) string {
	const chars = "0123456789abcdef"
	out := make([]byte, len(value)*2)
	for i, b := range value {
		out[i*2], out[i*2+1] = chars[b>>4], chars[b&15]
	}
	return string(out)
}
