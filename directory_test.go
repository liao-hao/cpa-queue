package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi"
)

type directoryHost struct {
	calls int
	fail  bool
}

func (h *directoryHost) Do(method string, in, out any, wait bool) error {
	h.calls++
	if method != pluginabi.MethodHostAuthList || wait || h.fail {
		return errors.New("sensitive host detail")
	}
	return json.Unmarshal([]byte(`{"files":[
        {"id":"raw-private.json","provider":"codex","account_type":"oauth","email":"alice@example.invalid","name":"private","path":"private","note":"private"},
        {"id":"token-only","provider":"Gemini","account_type":"api_key","account":"should-not-appear@example.invalid"},
        {"id":"other","provider":"private-provider","account_type":"private-kind","email":"Private <private@example.invalid>"},
        {"id":"named","provider":" OpenAI-Compatible-private-channel ","account_type":"api_key"},
        {"id":"gem-cli","provider":"gemini-cli","account_type":"oauth"},
        {"id":"status-only","status":" DISABLED ","disabled":false,"email":"disabled@example.invalid"},
        {"id":"disabled","disabled":true,"email":"disabled@example.invalid"},
        {"email":"missing-id@example.invalid"}
    ]}`), out)
}

func TestDirectoryIsAdminOnlyAndIndependent(t *testing.T) {
	g := newGate()
	h := &directoryHost{}
	for _, p := range []string{resourcePath, statusPath, resourcePath + "/accounts", "/v0/resource/plugins/cpa-queue/accounts"} {
		r, err := g.serve(http.MethodGet, p, h)
		if err != nil || h.calls != 0 || strings.Contains(string(r.Body), "alice@example.invalid") {
			t.Fatal("lookup outside the authenticated directory")
		}
	}
	r, err := g.serve(http.MethodPost, directoryPath, h)
	if err != nil || r.StatusCode != 404 || h.calls != 0 {
		t.Fatal("write or unsupported method")
	}
	r, err = g.serve(http.MethodGet, directoryPath, h)
	if err != nil || r.StatusCode != 200 || r.Headers.Get("Cache-Control") != "no-store" || h.calls != 1 {
		t.Fatal("directory")
	}
	var data struct {
		Accounts []credential `json:"accounts"`
	}
	if json.Unmarshal(r.Body, &data) != nil || len(data.Accounts) != 5 {
		t.Fatal("unexpected rows")
	}
	for i, want := range []credential{
		{Code: authKey("raw-private.json").code(), Email: "alice@example.invalid", Provider: "Codex", Kind: "oauth"},
		{Code: authKey("token-only").code(), Provider: "Gemini", Kind: "api_key"},
		{Code: authKey("other").code()},
		{Code: authKey("named").code(), Provider: "OpenAI Compatible", Kind: "api_key"},
		{Code: authKey("gem-cli").code(), Provider: "Gemini CLI", Kind: "oauth"},
	} {
		if data.Accounts[i] != want {
			t.Errorf("incorrect credential projection at row %d", i)
		}
	}
	for _, text := range []string{"private", "token-only", "disabled", "missing-id", "should-not-appear"} {
		if strings.Contains(string(r.Body), text) {
			t.Fatal("raw metadata exposed")
		}
	}
	h.fail = true
	r, err = g.serve(http.MethodGet, directoryPath, h)
	if err != nil || r.StatusCode != 503 || strings.Contains(string(r.Body), "sensitive") {
		t.Fatal("unexpected host error detail")
	}
	if !g.acquire("id", "m", "") {
		t.Fatal("directory failure affected admission")
	}
}
