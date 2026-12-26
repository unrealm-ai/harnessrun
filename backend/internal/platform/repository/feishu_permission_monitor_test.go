package repository

import (
	"context"
	"testing"
	"time"

	"github.com/unrealm-ai/harnessrun/backend/internal/platform/service"
)

func TestFeishuPermissionObservationsFollowCredentialGeneration(t *testing.T) {
	_, channels, store, binding, actor, _ := directoryFixture(t)
	ctx := context.Background()
	provider := &setupProvider{ready: true}
	setup := service.FeishuSetupService{Channels: channels, Provider: provider}
	// The fixture has a different bot/tenant. Read-only evidence for an
	// unexpected installation must not make permissions ready.
	if worked, err := setup.CheckNextBinding(ctx); err != nil || !worked {
		t.Fatal(worked, err)
	}
	read := func() service.ChannelBinding {
		t.Helper()
		value, err := channels.ObservedProvider(ctx, binding.WorkspaceID, actor, binding.AgentID, "feishu")
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	if observed := read(); observed.PermissionDiagnostics == nil || observed.PermissionDiagnostics.Ready ||
		observed.PermissionDiagnostics.ErrorCode != "feishu_identity_mismatch" || len(observed.PermissionGroups) == 0 {
		t.Fatal("current permission diagnostic was not published", observed.PermissionDiagnostics)
	}
	if _, err := store.DB.Exec(`UPDATE platform_feishu_permission_checks SET next_check_at=now() WHERE binding_id=$1`, binding.ID); err != nil {
		t.Fatal(err)
	}
	oldClaim, err := store.ClaimFeishuPermissionCheck(ctx)
	if err != nil || oldClaim == nil {
		t.Fatal(oldClaim, err)
	}
	current := read()
	secret := "rotated-synthetic-secret"
	if _, err = channels.PutProvider(ctx, binding.WorkspaceID, actor, binding.AgentID, "feishu",
		service.ChannelPut{Version: current.Revision, AppID: current.AppID, AppSecret: &secret, Enabled: true, History: service.ChannelHistory{Limit: 20}, Access: service.ChannelAccess{Mode: "allowlist"}}); err != nil {
		t.Fatal(err)
	}
	if err = store.FinishFeishuPermissionCheck(ctx, *oldClaim, service.FeishuDiagnostics{Ready: true}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := read(); got.PermissionDiagnostics != nil || got.Generation == oldClaim.Binding.Generation {
		t.Fatal("old credential evidence survived rotation", got.PermissionDiagnostics)
	}
	if worked, err := setup.CheckNextBinding(ctx); err != nil || !worked || read().PermissionDiagnostics == nil {
		t.Fatal(worked, err)
	}
}
