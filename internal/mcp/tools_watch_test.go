package mcp

// This file proves the watch tools of MCP-05 (S1, S7) over stdio: watch_list
// (read), watch_add, watch_run and watch_remove mirror the four CLI
// subcommands over internal/app, without inventing a confirmation the CLI
// does not have, and watch_run keeps the stdout sink off the protocol
// channel.

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestWatchToolsMirrorTheCLISubcommands(t *testing.T) {
	edictosURL := gapBodyFixture(t, "application/rss+xml", gapCapture(t, "edictos", "edictos.rss"))
	a := gapFixtureApp(t, map[string]string{"ALICANTE_BASE_URL_EDICTOS": edictosURL}, app.WithClock(func() time.Time {
		return time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	}))
	defer func() { _ = a.Close() }()
	session := serverOverPipes(t, a)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "watch_list"})
	if err != nil {
		t.Fatalf("tools/call watch_list: %v", err)
	}
	if res.IsError {
		t.Fatalf("watch_list answered a tool error: %s", res.Content)
	}
	empty := decodeEnvelope(t, textOf(t, res))
	if len(empty.Data) != 0 {
		t.Errorf("watch_list on a fresh config carried %d items, want none", len(empty.Data))
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "watch_add",
		Arguments: map[string]any{
			"type":    "notice",
			"subject": "anuncio",
			"every":   "30m",
			"sink":    []string{"stdout"},
		},
	})
	if err != nil {
		t.Fatalf("tools/call watch_add: %v", err)
	}
	if res.IsError {
		t.Fatalf("watch_add answered a tool error: %s", res.Content)
	}
	added := decodeEnvelope(t, textOf(t, res))
	if len(added.Data) != 1 {
		t.Fatalf("watch_add carried %d items, want the saved spec", len(added.Data))
	}
	spec, _ := added.Data[0].(map[string]any)
	if spec["id"] != "vigilancia-notice-anuncio" {
		t.Errorf("watch_add id = %v, want vigilancia-notice-anuncio", spec["id"])
	}
	if spec["type"] != "notice" || spec["subject"] != "anuncio" || spec["every"] != "30m0s" {
		t.Errorf("watch_add spec = %v", spec)
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{Name: "watch_list"})
	if err != nil {
		t.Fatalf("tools/call watch_list: %v", err)
	}
	if res.IsError {
		t.Fatalf("watch_list answered a tool error: %s", res.Content)
	}
	listed := decodeEnvelope(t, textOf(t, res))
	if len(listed.Data) != 1 {
		t.Errorf("watch_list carried %d items, want the saved one", len(listed.Data))
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "watch_run",
		Arguments: map[string]any{"id": "vigilancia-notice-anuncio"},
	})
	if err != nil {
		t.Fatalf("tools/call watch_run: %v", err)
	}
	if res.IsError {
		t.Fatalf("watch_run answered a tool error: %s", res.Content)
	}
	run := decodeEnvelope(t, textOf(t, res))
	if len(run.Data) != 1 {
		t.Fatalf("watch_run carried %d items, want one executed vigilance", len(run.Data))
	}
	entry, _ := run.Data[0].(map[string]any)
	if entry["watch_id"] != "vigilancia-notice-anuncio" {
		t.Errorf("watch_run watch_id = %v", entry["watch_id"])
	}
	if notice, _ := entry["notice"].(string); !strings.Contains(notice, "Primera ejecución") {
		t.Errorf("watch_run notice = %q, want the baseline sentence", notice)
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "watch_remove",
		Arguments: map[string]any{"id": "vigilancia-notice-anuncio"},
	})
	if err != nil {
		t.Fatalf("tools/call watch_remove: %v", err)
	}
	if res.IsError {
		t.Fatalf("watch_remove answered a tool error: %s", res.Content)
	}
	removed := decodeEnvelope(t, textOf(t, res))
	if len(removed.Data) != 1 {
		t.Fatalf("watch_remove carried %d items, want one", len(removed.Data))
	}
	item, _ := removed.Data[0].(map[string]any)
	if item["id"] != "vigilancia-notice-anuncio" || item["removed"] != true {
		t.Errorf("watch_remove item = %v", item)
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{Name: "watch_list"})
	if err != nil {
		t.Fatalf("tools/call watch_list: %v", err)
	}
	after := decodeEnvelope(t, textOf(t, res))
	if len(after.Data) != 0 {
		t.Errorf("watch_list after remove carried %d items, want none", len(after.Data))
	}
}

// TestWatchToolsRefuseAConfirmArgument: the CLI subcommands of watch carry
// no --confirm, so a confirm argument of the agent is an unknown argument
// (usage 2), never a hidden confirmation gate.
func TestWatchToolsRefuseAConfirmArgument(t *testing.T) {
	a := gapFixtureApp(t, nil)
	session := serverOverPipes(t, a)
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"watch_add", map[string]any{"type": "notice", "subject": "x", "every": "30m", "sink": []string{"stdout"}, "confirm": true}},
		{"watch_run", map[string]any{"id": "x", "confirm": true}},
		{"watch_remove", map[string]any{"id": "x", "confirm": true}},
	} {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
		if err != nil {
			t.Fatalf("tools/call %s: %v", tc.name, err)
		}
		if !res.IsError {
			t.Errorf("%s accepted a confirm argument", tc.name)
			continue
		}
		eType, eCode := decodeErrorEnvelope(t, textOf(t, res))
		if eType != "usage" || eCode != 2 {
			t.Errorf("%s confirm = %s/%d, want usage/2", tc.name, eType, eCode)
		}
	}
}

// TestWatchAnnotations: watch_remove, watch_add and watch_run are mutating;
// watch_list is read-only. The annotation is the SDK contract.
func TestWatchAnnotations(t *testing.T) {
	session := serverOverPipes(t, gapFixtureApp(t, nil))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	want := map[string]bool{"watch_list": true, "watch_add": false, "watch_run": false, "watch_remove": false}
	for _, tool := range res.Tools {
		readOnly, ok := want[tool.Name]
		if !ok {
			continue
		}
		if tool.Annotations == nil {
			t.Errorf("tool %s carries no annotations", tool.Name)
			continue
		}
		if tool.Annotations.ReadOnlyHint != readOnly {
			t.Errorf("tool %s readOnlyHint = %v, want %v", tool.Name, tool.Annotations.ReadOnlyHint, readOnly)
		}
		if !readOnly {
			if tool.Annotations.DestructiveHint == nil || !*tool.Annotations.DestructiveHint {
				t.Errorf("mutating tool %s does not declare destructiveHint", tool.Name)
			}
		}
	}
}
