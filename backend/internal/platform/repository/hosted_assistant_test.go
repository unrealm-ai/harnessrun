package repository

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/unrealm-ai/harnessrun/backend/internal/platform/service"
)

func TestHostedAssistantModelAdmissionAndRetry(t *testing.T) {
	f := modelProxyFixture(t)
	c := proxyBrowserClient(t)
	owner, w := f.register(t, c, "assistant-setup@example.test")
	if worked, err := f.assistant.ProvisionNext(t.Context()); !worked || err != nil {
		t.Fatal(worked, err)
	}
	entry, err := f.assistant.Entry(t.Context(), w, owner)
	if err != nil || entry.AgentID == "" || len(entry.Cards) != 3 {
		t.Fatal(entry, err)
	}
	base := "/workspaces/" + w
	conversation := f.api(t, c, "POST", base+"/conversations/web-direct", map[string]string{"agent_id": entry.AgentID}, "", 200)
	body := map[string]any{"conversation_id": conversation["id"], "mode": "chat", "input": map[string]string{"text": entry.Cards[0].Input}}
	key := service.NewID()
	assertMissing := func(response map[string]any) {
		t.Helper()
		if !strings.Contains(fmt.Sprint(response), "assistant_model_required") {
			t.Fatal(response)
		}
	}
	assertMissing(f.api(t, c, "POST", base+"/sessions", body, key, 422))
	var count int
	if err := f.db.QueryRow(`SELECT count(*) FROM manager_sessions WHERE agent_id=$1`, entry.AgentID).Scan(&count); err != nil || count != 0 {
		t.Fatal("rejected message started a session", count, err)
	}
	official := f.createModel(t, c, "chat_completions", true)
	local := service.NewID()
	reviewExec(t, f.db, `INSERT INTO platform_model_profiles
 (id,workspace_id,name,protocol,base_url,model_id,version,has_key,validated,credential,credential_revision,vision_status,enabled,is_default,tested_at)
 VALUES($1,$2,'Local default','chat_completions','https://example.test/v1','local',1,true,true,'',1,'unknown',true,true,now())`, local, w)
	if worked, err := f.assistant.ProvisionNext(t.Context()); !worked || err != nil {
		t.Fatal(worked, err)
	}
	if v, err := f.assistant.Entry(t.Context(), w, owner); err != nil || v.AgentID != entry.AgentID || len(v.Cards) != len(entry.Cards) {
		t.Fatal("configuration must not hide the home cards or recreate the assistant", v, err)
	}
	chat := f.api(t, c, "POST", base+"/sessions", body, key, 201)["id"].(string)
	entryResponse := f.api(t, c, "GET", base+"/assistant", nil, "", 200)
	cards, ok := entryResponse["cards"].([]any)
	if !ok || len(cards) != len(entry.Cards) || entryResponse["agent_id"] != entry.AgentID {
		t.Fatal("an existing chat must not hide the home cards", entryResponse)
	}
	if _, present := entryResponse["experienced"]; present {
		t.Fatal("entry must not expose the removed completion marker")
	}
	var selected string
	if err := f.db.QueryRow(`SELECT configuration->>'platform_model_id' FROM manager_sessions WHERE id=$1`, chat).Scan(&selected); err != nil || selected != official {
		t.Fatal("platform default should win", selected, err)
	}
	reviewExec(t, f.db, `UPDATE platform_model_profiles SET enabled=false,is_default=false WHERE id=$1`, local)
	reviewExec(t, f.db, `UPDATE platform_proxy_models SET enabled=false,is_default=false WHERE id=$1`, official)
	newBody := map[string]string{"text": "Retry after configuration"}
	if failure := f.api(t, c, "POST", base+"/sessions/"+chat+"/inputs", newBody, service.NewID(), 422); !strings.Contains(fmt.Sprint(failure), "configuration_unusable") {
		t.Fatal(failure)
	}
	if err := f.db.QueryRow(`SELECT count(*) FROM manager_inputs WHERE session_id=$1`, chat).Scan(&count); err != nil || count != 1 {
		t.Fatal("rejected message was queued", count, err)
	}

	// This fixture has no executor: mark the initial request settled before
	// retrying in the same chat, after the bound platform model is enabled again.
	reviewExec(t, f.db, `UPDATE manager_inputs SET status='canceled' WHERE session_id=$1`, chat)
	reviewExec(t, f.db, `UPDATE platform_proxy_models SET enabled=true,is_default=true WHERE id=$1`, official)
	f.api(t, c, "POST", base+"/sessions/"+chat+"/inputs", newBody, service.NewID(), 201)
	var payer string
	if err := f.db.QueryRow(`SELECT s.configuration->>'platform_model_id', k.payer_account_id
 FROM manager_sessions s JOIN platform_agent_model_keys k ON k.agent_id=s.agent_id WHERE s.id=$1`, chat).Scan(&selected, &payer); err != nil || selected != official || payer != owner {
		t.Fatal("platform fallback must bill the workspace owner", selected, payer, err)
	}
}

func TestHostedAssistantBindsFirstUsableWorkspaceModelOnce(t *testing.T) {
	ctx, db := t.Context(), workspaceTestDB(t)
	owner := service.NewID()
	insertWorkspaceAccount(t, db, owner, "assistant-model@example.test")
	w, err := (&service.WorkspaceService{Store: NewWorkspaceStore(db)}).Create(ctx, owner, "Models", "")
	if err != nil {
		t.Fatal(err)
	}
	if worked, err := (&HostedAssistantStore{DB: db}).ProvisionNext(ctx); !worked || err != nil {
		t.Fatal(worked, err)
	}
	save := func(id, protocol string, enabled bool) {
		t.Helper()
		baseURL := ""
		if protocol != service.LocalCodexProtocol {
			baseURL = "https://example.test/v1"
		}
		if err := NewModelStore(db).WithWorkspace(ctx, w.ID, func(tx service.ModelTx) error {
			return tx.Save(ctx, service.ModelProfile{ID: id, Name: "Fixture", ModelID: "fixture", Protocol: protocol, BaseURL: baseURL,
				Version: 1, CredentialRevision: 1, VisionStatus: "unknown", Enabled: enabled, Validated: true, TestedAt: time.Now()}, true)
		}); err != nil {
			t.Fatal(err)
		}
	}
	first := service.NewID()
	save(service.NewID(), "chat_completions", false)
	save(first, service.LocalCodexProtocol, true)
	save(service.NewID(), "chat_completions", true)
	var model, harness string
	var follows bool
	if err := db.QueryRow(`SELECT a.model_profile_id,a.harness,a.follows_default_model FROM platform_agents a
 JOIN platform_workspaces w ON w.assistant_agent_id=a.id WHERE w.id=$1`, w.ID).Scan(&model, &harness, &follows); err != nil || model != first || harness != "codex" || follows {
		t.Fatal(model, harness, follows, err)
	}
}
