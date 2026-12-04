// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

package openai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wavetermdev/waveterm/pkg/aiusechat/uctypes"
)

const summaryRejectBody = `{"error":{"message":"Your organization must be verified to generate reasoning summaries.","type":"invalid_request_error","param":"reasoning.summary","code":"unsupported_value"}}`

type recordedRequest struct {
	Summary string
	Body    string
}

// newSummaryTestServer rejects any request that asks for a reasoning summary with rejectToken
func newSummaryTestServer(t *testing.T, rejectToken string, reqs *[]recordedRequest) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req OpenAIRequest
		if err := json.Unmarshal(body, &req); err != nil {
			t.Errorf("bad request body: %v", err)
		}
		var summary string
		if req.Reasoning != nil {
			summary = req.Reasoning.Summary
		}
		*reqs = append(*reqs, recordedRequest{Summary: summary, Body: string(body)})
		if summary != "" && r.Header.Get("Authorization") == "Bearer "+rejectToken {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(summaryRejectBody))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func makeSummaryTestOpts(endpoint string, apiToken string) uctypes.WaveChatOpts {
	return uctypes.WaveChatOpts{
		ChatId:   "chat",
		ClientId: "client",
		TabState: "<TabState>tab-context</TabState>",
		Config: uctypes.AIOptsType{
			Model:         "gpt-6.1-terra",
			Endpoint:      endpoint,
			APIToken:      apiToken,
			ThinkingLevel: uctypes.ThinkingLevelMedium,
		},
	}
}

func makeUserInputs() []any {
	return []any{OpenAIMessage{
		Role:    "user",
		Content: []OpenAIMessageContent{{Type: "input_text", Text: "hello"}},
	}}
}

func TestSendOpenAIRequestRetriesWithoutSummary(t *testing.T) {
	var reqs []recordedRequest
	srv := newSummaryTestServer(t, "unverified", &reqs)
	opts := makeSummaryTestOpts(srv.URL, "unverified")
	inputs := makeUserInputs()

	for i := 0; i < 2; i++ {
		resp, err := sendOpenAIRequest(context.Background(), srv.Client(), inputs, opts, nil)
		if err != nil {
			t.Fatalf("request %d: unexpected error: %v", i, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i, resp.StatusCode)
		}
		resp.Body.Close()
	}

	// rejected, retried without summary, then the summary is skipped up front
	if len(reqs) != 3 {
		t.Fatalf("expected 3 requests, got %d", len(reqs))
	}
	if reqs[0].Summary != "auto" || reqs[1].Summary != "" || reqs[2].Summary != "" {
		t.Fatalf("unexpected summary sequence: %q, %q, %q", reqs[0].Summary, reqs[1].Summary, reqs[2].Summary)
	}
	for i, req := range reqs {
		if n := strings.Count(req.Body, "tab-context"); n != 1 {
			t.Fatalf("request %d: expected tab state once, found %d times", i, n)
		}
	}
	if msg := inputs[0].(OpenAIMessage); len(msg.Content) != 1 {
		t.Fatalf("caller inputs were modified: %d content blocks", len(msg.Content))
	}
}

func TestSendOpenAIRequestSummaryRejectionIsPerToken(t *testing.T) {
	var reqs []recordedRequest
	srv := newSummaryTestServer(t, "unverified-org", &reqs)

	resp, err := sendOpenAIRequest(context.Background(), srv.Client(), makeUserInputs(), makeSummaryTestOpts(srv.URL, "unverified-org"), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	resp.Body.Close()

	reqs = nil
	resp, err = sendOpenAIRequest(context.Background(), srv.Client(), makeUserInputs(), makeSummaryTestOpts(srv.URL, "verified-org"), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	resp.Body.Close()
	if len(reqs) != 1 || reqs[0].Summary != "auto" {
		t.Fatalf("expected a different token to still request summaries, got %+v", reqs)
	}
}

func TestSendOpenAIRequestPassesThroughOtherErrors(t *testing.T) {
	requestCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"message":"bad model","type":"invalid_request_error","param":"model"}}`))
	}))
	defer srv.Close()

	resp, err := sendOpenAIRequest(context.Background(), srv.Client(), makeUserInputs(), makeSummaryTestOpts(srv.URL, "token"), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
	if requestCount != 1 {
		t.Fatalf("expected no retry, got %d requests", requestCount)
	}
	httpErr := parseOpenAIHTTPError(resp)
	if httpErr == nil || httpErr.Error() != "openai 400 Bad Request: bad model" {
		t.Fatalf("unexpected error: %v", httpErr)
	}
}
