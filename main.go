// CPA Queue uses CLIProxyAPI's native plugin ABI v2.
package main

import "C"
import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"unsafe"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi"
	wire "github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi/v2"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi/v2/native"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

const (
	version       = "0.3.7"
	repository    = "https://github.com/liao-hao/cpa-queue"
	resourcePath  = "/v0/resource/plugins/cpa-queue/dashboard"
	statusPath    = "/v0/management/cpa-queue/status"
	directoryPath = "/v0/management/cpa-queue/accounts"
)

//go:embed web/index.html
var page []byte

//go:embed web/style.css
var css []byte

//go:embed web/sha256.js
var callerHashJS []byte

//go:embed web/app.js
var appJS []byte

var js = bytes.Join([][]byte{callerHashJS, appJS}, []byte("\n"))

var dashboard = bytes.Replace(bytes.Replace(page, []byte("/*QUEUE_CSS*/"), css, 1), []byte("/*QUEUE_JS*/"), js, 1)
var scriptHash = sha256.Sum256(js)
var scriptSource = "'sha256-" + base64.StdEncoding.EncodeToString(scriptHash[:]) + "'"

var slots = newGate()

type capabilities struct {
	SessionBindingAdvisor            bool `json:"session_binding_advisor"`
	RequestInterceptor               bool `json:"request_interceptor"`
	RequestInterceptorOmitBodyBefore bool `json:"request_interceptor_omit_body_before"`
	RequestInterceptorOmitBodyAfter  bool `json:"request_interceptor_omit_body_after"`
	RequestLifecyclePlugin           bool `json:"request_lifecycle_plugin"`
	ManagementAPI                    bool `json:"management_api"`
}
type registration struct {
	SchemaVersion uint32             `json:"schema_version"`
	Metadata      pluginapi.Metadata `json:"metadata"`
	Capabilities  capabilities       `json:"capabilities"`
}

func register() registration {
	c := defaults()
	return registration{
		SchemaVersion: pluginabi.SchemaVersion,
		Metadata: pluginapi.Metadata{
			Name: "CPA Queue", Version: version, Author: "liao-hao", GitHubRepository: repository,
			Logo: "https://raw.githubusercontent.com/liao-hao/cpa-queue/main/docs/icon.svg",
			ConfigFields: []pluginapi.ConfigField{
				{Name: "max_concurrency", Type: pluginapi.ConfigFieldTypeInteger, Default: c.Max, Description: "执行上限 · Concurrent requests per process (1–1000)"},
				{Name: "max_account_concurrency", Type: pluginapi.ConfigFieldTypeInteger, Default: c.PerAccount, Description: "单账号并发上限 · Per credential (0 = off, 1–1000)"},
				{Name: "max_queue", Type: pluginapi.ConfigFieldTypeInteger, Default: c.Queue, Description: "排队上限 · Waiting requests (0–1000)"},
				{Name: "wait_timeout", Type: pluginapi.ConfigFieldTypeString, Default: c.Wait.String(), Description: "最长等待 · Wait duration (0s–30s, e.g. 500ms)"},
				{Name: "timezone", Type: pluginapi.ConfigFieldTypeString, Default: c.Timezone, Description: "统计时区 · IANA timezone or UTC offset (e.g. UTC+8)"},
				{Name: "caller_aliases", Type: pluginapi.ConfigFieldTypeObject, Description: "调用方备注 · Map dashboard caller IDs to labels. Never enter API keys."},
			},
		},
		Capabilities: capabilities{SessionBindingAdvisor: true, RequestInterceptor: true, RequestInterceptorOmitBodyBefore: true,
			RequestInterceptorOmitBodyAfter: true, RequestLifecyclePlugin: true, ManagementAPI: true},
	}
}

type route struct{ Method, Path, Menu, Description string }
type routes struct {
	Routes    []route `json:"routes"`
	Resources []route `json:"resources"`
}

func (g *gate) serve(method, path string, host hostCalls) (pluginapi.ManagementResponse, error) {
	h := http.Header{"Cache-Control": {"no-store"}, "X-Content-Type-Options": {"nosniff"}, "Referrer-Policy": {"no-referrer"}}
	if method == http.MethodGet && path == resourcePath {
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src "+scriptSource+"; style-src 'unsafe-inline'; img-src data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'")
		return pluginapi.ManagementResponse{StatusCode: 200, Headers: h, Body: dashboard}, nil
	}
	// Only host-authenticated management routes may return runtime data.
	if method == http.MethodGet && path == directoryPath {
		h.Set("Content-Type", "application/json; charset=utf-8")
		if host != nil {
			if body, err := directory(host); err == nil {
				return pluginapi.ManagementResponse{StatusCode: 200, Headers: h, Body: body}, nil
			}
		}
		return pluginapi.ManagementResponse{StatusCode: 503, Headers: h, Body: []byte(`{"error":"account_directory_unavailable"}`)}, nil
	}
	if method == http.MethodGet && path == statusPath {
		body, err := json.Marshal(g.snapshot())
		h.Set("Content-Type", "application/json; charset=utf-8")
		return pluginapi.ManagementResponse{StatusCode: 200, Headers: h, Body: body}, err
	}
	return pluginapi.ManagementResponse{StatusCode: 404, Headers: h}, nil
}

func capacityResponse(ok bool) pluginapi.RequestInterceptResponse {
	if ok {
		return pluginapi.RequestInterceptResponse{}
	}
	return pluginapi.RequestInterceptResponse{
		Terminate: true, StatusCode: http.StatusTooManyRequests,
		ResponseHeaders: http.Header{"Retry-After": {"1"}, "Content-Type": {"application/json"}},
		ResponseBody:    []byte(`{"error":{"type":"local_capacity","message":"Local queue full, timed out, or credential unavailable"}}`),
	}
}

func handle(call *wire.Call) (*wire.Result, error) {
	var out any
	switch call.Method() {
	case pluginabi.MethodPluginRegister, pluginabi.MethodPluginReconfigure:
		var req struct {
			ConfigYAML    []byte `json:"config_yaml"`
			SchemaVersion uint32 `json:"schema_version"`
		}
		if err := call.Borrow(&req); err != nil {
			return nil, err
		}
		if req.SchemaVersion < pluginabi.SchemaVersionRequestInterceptorOmitBody {
			return nil, errors.New("unsupported plugin schema")
		}
		slots.reload(req.ConfigYAML)
		out = register()
	case pluginabi.MethodRequestInterceptBefore:
		var req pluginapi.RequestInterceptRequest
		if err := call.Borrow(&req); err != nil {
			return nil, err
		}
		pin, _ := req.Metadata["pinned_auth_id"].(string)
		out = capacityResponse(slots.admit(req.RequestID, modelLabel(req.Model), callerCode(req.CallerScope), authKey(pin)))
	case pluginabi.MethodSchedulerPick:
		var req pluginapi.SchedulerPickRequest
		if err := call.Borrow(&req); err != nil {
			return nil, err
		}
		out = slots.advise(req.Candidates)
	case pluginabi.MethodRequestInterceptAfter:
		var req pluginapi.RequestInterceptRequest
		if err := call.Borrow(&req); err != nil {
			return nil, err
		}
		account, _ := req.Metadata["selected_auth_id"].(string)
		out = capacityResponse(slots.selectAccount(req.RequestID, authKey(account)))
	case pluginabi.MethodRequestComplete:
		var req pluginapi.RequestCompletion
		if err := call.Borrow(&req); err != nil {
			return nil, err
		}
		slots.complete(req.RequestID)
		out = struct{}{}
	case pluginabi.MethodManagementRegister:
		out = routes{
			Routes:    []route{{Method: "GET", Path: statusPath}, {Method: "GET", Path: directoryPath}},
			Resources: []route{{Path: "/dashboard", Menu: "并发队列 · Queue", Description: "Codex WebSocket / HTTP 全局和单账号并发限制、请求排队与限流监控 · CLIProxyAPI per-account concurrency limiter, FIFO queue and CPAMP dashboard"}},
		}
	case pluginabi.MethodManagementHandle:
		var req pluginapi.ManagementRequest
		if err := call.Borrow(&req); err != nil {
			return nil, err
		}
		resp, err := slots.serve(req.Method, req.Path, call.HostClient())
		if err != nil {
			return nil, err
		}
		out = resp
	case pluginabi.MethodPluginQuiesce:
		return nil, nil
	default:
		return nil, errors.New("unsupported plugin method")
	}
	return &wire.Result{Data: out}, nil
}

//export cliproxy_plugin_init_v2
func cliproxy_plugin_init_v2(host, plugin unsafe.Pointer) C.int {
	return C.int(native.Init(host, plugin, handle, nil))
}

func main() {}
