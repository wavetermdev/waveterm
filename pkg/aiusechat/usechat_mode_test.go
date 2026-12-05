// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

package aiusechat

import (
	"testing"

	"github.com/wavetermdev/waveterm/pkg/aiusechat/uctypes"
	"github.com/wavetermdev/waveterm/pkg/wconfig"
)

func TestApplyProviderDefaultsGroq(t *testing.T) {
	config := wconfig.AIModeConfigType{
		Provider: uctypes.AIProvider_Groq,
	}
	applyProviderDefaults(&config)
	if config.APIType != uctypes.APIType_OpenAIChat {
		t.Fatalf("expected API type %q, got %q", uctypes.APIType_OpenAIChat, config.APIType)
	}
	if config.Endpoint != GroqChatEndpoint {
		t.Fatalf("expected endpoint %q, got %q", GroqChatEndpoint, config.Endpoint)
	}
	if config.APITokenSecretName != GroqAPITokenSecretName {
		t.Fatalf("expected API token secret name %q, got %q", GroqAPITokenSecretName, config.APITokenSecretName)
	}
}

func TestApplyProviderDefaultsMorse(t *testing.T) {
	config := wconfig.AIModeConfigType{
		Provider: uctypes.AIProvider_Morse,
	}
	applyProviderDefaults(&config)
	if config.APIType != uctypes.APIType_OpenAIChat {
		t.Fatalf("expected API type %q, got %q", uctypes.APIType_OpenAIChat, config.APIType)
	}
	if config.Endpoint != MorseChatEndpoint {
		t.Fatalf("expected endpoint %q, got %q", MorseChatEndpoint, config.Endpoint)
	}
	if config.APITokenSecretName != MorseAPITokenSecretName {
		t.Fatalf("expected API token secret name %q, got %q", MorseAPITokenSecretName, config.APITokenSecretName)
	}
}

func TestApplyProviderDefaultsKeepsProxyURL(t *testing.T) {
	config := wconfig.AIModeConfigType{
		Provider: uctypes.AIProvider_OpenAI,
		Model:    "gpt-5-mini",
		ProxyURL: "http://localhost:8080",
	}
	applyProviderDefaults(&config)
	if config.ProxyURL != "http://localhost:8080" {
		t.Fatalf("expected proxy URL to be preserved, got %q", config.ProxyURL)
	}
}

func TestApplyProviderDefaultsOpenAIGPT6(t *testing.T) {
	for _, model := range []string{"gpt-6-luna", "gpt-6.1-terra", "gpt-6.2-sol"} {
		config := wconfig.AIModeConfigType{
			Provider: uctypes.AIProvider_OpenAI,
			Model:    model,
		}
		applyProviderDefaults(&config)
		if config.APIType != uctypes.APIType_OpenAIResponses {
			t.Fatalf("%s: expected API type %q, got %q", model, uctypes.APIType_OpenAIResponses, config.APIType)
		}
		if config.Endpoint != OpenAIResponsesEndpoint {
			t.Fatalf("%s: expected endpoint %q, got %q", model, OpenAIResponsesEndpoint, config.Endpoint)
		}
		if len(config.Capabilities) != 3 {
			t.Fatalf("%s: expected tools/images/pdfs capabilities, got %v", model, config.Capabilities)
		}
	}
}

func TestAreModelsCompatibleOpenAIResponses(t *testing.T) {
	tests := []struct {
		model1, model2 string
		want           bool
	}{
		{"gpt-5.1", "gpt-6.2-sol", true},
		{"gpt-5-mini", "gpt-6.1-terra", true},
		{"gpt-6-luna", "gpt-6.2-sol", true},
		{"gpt-5.4", "gpt-5", true},
		{"gpt-6.1-terra", "gpt-4o", false},
		{"gpt-6", "gpt-60", false},
		{"gpt-5.", "gpt-5", false},
	}
	for _, tt := range tests {
		got := uctypes.AreModelsCompatible(uctypes.APIType_OpenAIResponses, tt.model1, tt.model2)
		if got != tt.want {
			t.Errorf("AreModelsCompatible(%q, %q) = %v, want %v", tt.model1, tt.model2, got, tt.want)
		}
	}
	if uctypes.AreModelsCompatible(uctypes.APIType_OpenAIChat, "gpt-5.1", "gpt-6.2-sol") {
		t.Errorf("expected openai-chat models to require an exact match")
	}
}
