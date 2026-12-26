package service

import (
	"strings"
	"testing"
)

func TestApplyHarnessPromptInjectsHarnessRunCLIScopes(t *testing.T) {
	chat := HarnessConfig{
		Mode:               "chat",
		ChatPromptSections: true,
		HarnessRunCLIGrant:       "signed.grant",
		HarnessRunCLIScopes:      []string{"schedule", "todo", "employee_self", "group_history", "image"},
		Employee:           EmployeePrompt{Name: "小蓝", Role: "运营"},
	}
	ApplyHarnessPrompt(&chat)
	if chat.ChatTurnInstruction == nil {
		t.Fatal("expected ChatTurnInstruction")
	}
	got := *chat.ChatTurnInstruction
	for _, want := range []string{"harnessrun schedule", "harnessrun todo", "harnessrun employee get|resources|update", "harnessrun group-history", "harnessrun media", "`image`"} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in chat turn instruction:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"harnessrun xhs", "harnessrun space-history", "harnessrun trigger", "edit-image", "video", "ffmpeg", "create"} {
		if strings.Contains(got, unwanted) && unwanted != "create" {
			t.Fatalf("did not expect unauthorized %q in chat turn instruction:\n%s", unwanted, got)
		}
	}
	if strings.Contains(got, "employee list|create") {
		t.Fatalf("ordinary employee must not see assistant employee commands:\n%s", got)
	}

	task := HarnessConfig{
		Mode:          "task",
		HarnessRunCLIGrant:  "signed.grant",
		HarnessRunCLIScopes: []string{"employee_full", "space_history", "video", "xhs_comment", "xhs_note"},
		Employee:      EmployeePrompt{Name: "HarnessRun 助手"},
	}
	ApplyHarnessPrompt(&task)
	for _, want := range []string{"employee list|create|get|resources|update", "harnessrun space-history", "harnessrun media video", "单镜头素材", "Python", "Pillow", "ffmpeg", "ffprobe", "max_runtime_ms: 1860000", "propose-note"} {
		if !strings.Contains(task.Configuration.Instruction, want) {
			t.Fatalf("expected %q in task instruction:\n%s", want, task.Configuration.Instruction)
		}
	}
}
