package main

import (
	"encoding/json"
	"net/mail"
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi"
)

// Only the authenticated management view requests this metadata. Keep the
// callback outside the queue lock and off the generation and polling paths.
type hostCalls interface {
	Do(method string, in, out any, wait bool) error
}

type authList struct {
	Files []struct {
		ID          string `json:"id"`
		Email       string `json:"email"`
		Provider    string `json:"provider"`
		AccountType string `json:"account_type"`
		Status      string `json:"status"`
		Disabled    bool   `json:"disabled"`
	} `json:"files"`
}

type credential struct {
	Code     string `json:"code"`
	Email    string `json:"email,omitempty"`
	Provider string `json:"provider,omitempty"`
	Kind     string `json:"kind,omitempty"`
}

// Custom providers can have arbitrary names. Only expose known display names.
var providerNames = map[string]string{
	"codex":                "Codex",
	"gemini":               "Gemini",
	"gemini-cli":           "Gemini CLI",
	"gemini-interactions":  "Gemini Interactions",
	"vertex":               "Vertex AI",
	"aistudio":             "AI Studio",
	"xai":                  "xAI",
	"qwen":                 "Qwen",
	"kimi":                 "Kimi",
	"kimi-ai":              "Kimi AI",
	"kimi.ai":              "Kimi AI",
	"iflow":                "iFlow",
	"copilot":              "GitHub Copilot",
	"devin":                "Devin",
	"meta":                 "Meta",
	"claude":               "Claude",
	"openai":               "OpenAI",
	"openai-compatibility": "OpenAI Compatible",
	"antigravity":          "Antigravity",
	"google-ultra":         "Google Ultra",
}

func directory(host hostCalls) ([]byte, error) {
	var list authList
	if err := host.Do(pluginabi.MethodHostAuthList, struct{}{}, &list, false); err != nil {
		return nil, err
	}
	entries := make([]credential, 0, len(list.Files))
	for _, f := range list.Files {
		if f.Disabled || strings.EqualFold(strings.TrimSpace(f.Status), "disabled") || f.ID == "" {
			continue
		}
		provider := strings.ToLower(strings.TrimSpace(f.Provider))
		if strings.HasPrefix(provider, "openai-compatible-") {
			provider = "openai-compatibility"
		}
		item := credential{
			Code:     authKey(f.ID).code(),
			Provider: providerNames[provider],
		}
		// The sibling "account" field can contain a raw API key.
		switch f.AccountType {
		case "api_key", "oauth":
			item.Kind = f.AccountType
		}
		// Never guess a mailbox from a file name, API key or account ID.
		email := strings.TrimSpace(f.Email)
		if len(email) > 0 && len(email) <= 254 && !secretLike(email) {
			if addr, err := mail.ParseAddress(email); err == nil && addr.Address == email {
				item.Email = email
			}
		}
		entries = append(entries, item)
	}
	return json.Marshal(struct {
		Accounts []credential `json:"accounts"`
	}{entries})
}
