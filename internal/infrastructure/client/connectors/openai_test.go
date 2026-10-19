package connectors

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"GList/internal/domain/platform"
)

func TestOpenAIProjectsTextAcrossTypedOutput(t *testing.T) {
	for _, test := range []struct {
		name, body, text string
		fail             bool
	}{
		{"reasoning before text", `{"output":[{"type":"reasoning","summary":[]},{"type":"message","content":[{"type":"output_text","text":"First summary"},{"type":"output_text","text":"Second summary"}]}]}`, "First summary\nSecond summary", false},
		{"refusal has no usable text", `{"output":[{"type":"message","content":[{"type":"refusal","refusal":"declined"}]}]}`, "", true},
		{"empty text is not success", `{"output":[{"type":"message","content":[{"type":"output_text","text":"  "}]}]}`, "", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
				if req.URL.String() != "https://api.openai.com/v1/responses" || req.Method != http.MethodPost {
					t.Errorf("unexpected endpoint: %s %s", req.Method, req.URL)
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(test.body))}, nil
			})}
			values := map[string]string{openAIKeyEnv: "fixture-key", openAIModelEnv: "fixture-model"}
			result, err := New(Options{HTTPClient: client, LookupEnv: func(key string) string { return values[key] }}).Execute(context.Background(), platform.ActionRequest{Provider: "openai", Action: "summarize", Mode: platform.Live, Input: platform.ActionInput{"text": "Learning"}})
			if test.fail {
				if !errors.Is(err, platform.ErrUpstream) {
					t.Fatalf("expected upstream error, got %+v %v", result, err)
				}
			} else if err != nil || result.Text != test.text {
				t.Fatalf("result=%+v err=%v", result, err)
			}
		})
	}
}
