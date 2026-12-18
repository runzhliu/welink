package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAIMLAPIDefaults(t *testing.T) {
	cfg := llmConfig{provider: "aimlapi"}
	defaultsFor(&cfg)
	if cfg.baseURL != "https://api.aimlapi.com/v1" || cfg.model != "deepseek/deepseek-v4-pro" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	// 用户已填写的 Base URL 与型号保持不变。
	cfg = llmConfig{provider: "aimlapi", baseURL: "https://example.test/v1", model: "openai/gpt-6-astra"}
	defaultsFor(&cfg)
	if cfg.baseURL != "https://example.test/v1" || cfg.model != "openai/gpt-6-astra" {
		t.Fatalf("explicit configuration was overwritten: %+v", cfg)
	}
}

func TestAIMLAPIProfileSendsKeyToExactHost(t *testing.T) {
	requests := 0
	mockLLMHTTP(t, func(req *http.Request) string {
		requests++
		if req.URL.Scheme != "https" || req.URL.Host != "api.aimlapi.com" || req.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected AI/ML API URL: %s", req.URL)
		}
		if req.Header.Get("Authorization") != "Bearer aimlapi-test-key" {
			t.Fatal("API key was not sent as a bearer token")
		}
		var body openAIRequest
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Model != "deepseek/deepseek-v4-pro" || !body.Stream {
			t.Fatalf("wrong request body: %+v", body)
		}
		return "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n"
	})
	prefs := Preferences{LLMProfiles: []LLMProfile{{ID: "aiml", Provider: "aimlapi", APIKey: "aimlapi-test-key"}}}
	model, err := testLLMConnProfile("aiml", prefs)
	if err != nil || model != "deepseek/deepseek-v4-pro" || requests != 1 {
		t.Fatalf("model=%q err=%v requests=%d", model, err, requests)
	}
}

func TestAIMLAPIKeyNotForwardedOnCrossHostRedirect(t *testing.T) {
	var foreign *http.Request
	client := &http.Client{Transport: llmTestTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "api.aimlapi.com" {
			return &http.Response{StatusCode: http.StatusTemporaryRedirect, Header: http.Header{"Location": []string{"https://untrusted.example/v1/chat/completions"}}, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
		}
		foreign = req
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")), Request: req}, nil
	})}
	stream, sync, fast := httpClientLLMStream, httpClientLLMSync, httpClientFast
	httpClientLLMStream, httpClientLLMSync, httpClientFast = client, client, client
	t.Cleanup(func() { httpClientLLMStream, httpClientLLMSync, httpClientFast = stream, sync, fast })

	cfg := llmConfig{provider: "aimlapi", apiKey: "aimlapi-test-key"}
	defaultsFor(&cfg)
	_ = streamOpenAICompat(func(StreamChunk) {}, []LLMMessage{{Role: "user", Content: "synthetic"}}, cfg)
	if foreign == nil {
		t.Fatal("redirect was not exercised")
	}
	if got := foreign.Header.Get("Authorization"); got != "" {
		t.Fatalf("API key leaked to a foreign host: %q", got)
	}
}
