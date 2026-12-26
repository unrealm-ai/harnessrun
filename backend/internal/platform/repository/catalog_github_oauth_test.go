package repository

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/unrealm-ai/harnessrun/backend/internal/platform/integration"
	"github.com/unrealm-ai/harnessrun/backend/internal/platform/service"
)

const githubIssuer = "https://github.com/login/oauth"
const githubMCP = "https://api.githubcopilot.com/mcp/readonly"

type githubFixture struct {
	t           *testing.T
	challenge   string
	redirectURI string
	verified    bool
}

func (f *githubFixture) RoundTrip(r *http.Request) (*http.Response, error) {
	var body string
	switch r.URL.String() {
	case "https://api.githubcopilot.com/.well-known/oauth-protected-resource/mcp/readonly":
		body = `{"resource":"https://api.githubcopilot.com/mcp/readonly","authorization_servers":["https://github.com/login/oauth"]}`
	case "https://github.com/.well-known/oauth-authorization-server/login/oauth":
		body = `{"issuer":"https://github.com/login/oauth","authorization_endpoint":"https://github.com/login/oauth/authorize","token_endpoint":"https://github.com/login/oauth/access_token","code_challenge_methods_supported":["S256"],"authorization_response_iss_parameter_supported":true}`
	case githubIssuer + "/access_token":
		if err := r.ParseForm(); err != nil {
			return nil, err
		}
		if r.PostForm.Get("client_id") != "fixture-app" || r.PostForm.Get("client_secret") != "fixture-secret" || r.Header.Get("Authorization") != "" || r.Header.Get("Accept") != "application/json" {
			f.t.Fatal("unexpected GitHub token request credentials or response format")
		}
		switch r.PostForm.Get("grant_type") {
		case "authorization_code":
			hash := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
			if base64.RawURLEncoding.EncodeToString(hash[:]) != f.challenge || r.PostForm.Get("redirect_uri") != f.redirectURI {
				f.t.Fatal("authorization code or PKCE mismatch")
			}
			body = `{"access_token":"access-1","refresh_token":"refresh-1","expires_in":28800,"token_type":"bearer","scope":""}`
			if r.PostForm.Get("code") == "probe-denied" {
				body = `{"access_token":"denied","token_type":"bearer"}`
			}
		case "refresh_token":
			if r.PostForm.Get("refresh_token") == "refresh-1" {
				body = `{"access_token":"access-2","refresh_token":"refresh-2","expires_in":28800,"token_type":"bearer"}`
			} else {
				body = `{"error":"bad_refresh_token"}`
			}
		default:
			f.t.Fatal("unexpected grant")
		}
	case githubMCP:
		switch r.Header.Get("Authorization") {
		case "Bearer access-1", "Bearer shared-pat", "Bearer denied":
		default:
			return &http.Response{StatusCode: http.StatusUnauthorized, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		var req struct {
			ID     int
			Method string
			Params struct{ Name string }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return nil, err
		}
		var result string
		switch req.Method {
		case "initialize":
			result = `{"protocolVersion":"2025-03-26","capabilities":{"tools":{}}}`
		case "notifications/initialized":
			result = "{}"
		case "tools/list":
			result = `{"tools":[{"name":"list_commits","inputSchema":{"type":"object"}}]}`
		case "tools/call":
			if req.Params.Name != "get_me" {
				f.t.Fatal("unexpected verification tool")
			}
			switch r.Header.Get("Authorization") {
			case "Bearer denied":
				result = `{"isError":true,"content":[{"type":"text","text":"access denied"}]}`
			case "Bearer shared-pat":
				result = `{"content":[{"type":"text","text":"team-account"}]}`
			default:
				f.verified = true
				result = `{"content":[{"type":"text","text":"oauth-account"}]}`
			}
		default:
			f.t.Fatal("unexpected MCP request")
		}
		body = fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":%s}`, req.ID, result)
	default:
		f.t.Fatal("unexpected destination", r.URL.Host, r.URL.Path)
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
}


func assertGitHubCatalogUpgrade(t *testing.T, store service.PluginStore, prober *integration.MCPProber, workspace, id, oldVersion string, latest service.Plugin) {
	t.Helper()
	ctx := t.Context()
	err := store.WithWorkspace(ctx, workspace, func(tx service.PluginTx) error {
		pinned, err := tx.GetVersion(ctx, id, oldVersion)
		if err != nil {
			return err
		}
		for _, tc := range []struct {
			def  service.Plugin
			want int
		}{{pinned, 0}, {latest, 5}} {
			live, err := prober.Probe(ctx, tc.def, "shared-pat")
			if err != nil {
				return err
			}
			n := 0
			branchCreate := false
			for _, tool := range live {
				if service.IsGitHubWriteTool(tool.Name) {
					n++
				}
				branchCreate = branchCreate || tool.Name == service.GitHubCreateBranch
			}
			if n != tc.want || branchCreate != (tc.want > 0) {
				t.Fatalf("GitHub version %s lists %d write tools, branch create=%v, want %d", tc.def.VersionID, n, branchCreate, tc.want)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
