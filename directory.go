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
		ID       string `json:"id"`
		Email    string `json:"email"`
		Disabled bool   `json:"disabled"`
	} `json:"files"`
}

type credential struct {
	Code  string `json:"code"`
	Email string `json:"email,omitempty"`
}

func directory(host hostCalls) ([]byte, error) {
	var list authList
	if err := host.Do(pluginabi.MethodHostAuthList, struct{}{}, &list, false); err != nil {
		return nil, err
	}
	entries := make([]credential, 0, len(list.Files))
	for _, f := range list.Files {
		if f.Disabled || f.ID == "" {
			continue
		}
		item := credential{Code: authKey(f.ID).code()}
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
