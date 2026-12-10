// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0
package wcore

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wavetermdev/waveterm/pkg/wavebase"
	"github.com/wavetermdev/waveterm/pkg/waveobj"
	"github.com/wavetermdev/waveterm/pkg/wstore"
)

// Reproduces issue #3517: when the only tab is closed, the next launch
// creates a replacement tab from EnsureInitialData -> CheckAndFixWindow ->
// CreateTab, which runs before the config watcher is started. That tab must
// still get the "tab:background" from settings.json.
func TestCreateTab_BeforeConfigWatcherStart_AppliesTabBackground(t *testing.T) {
	ctx := initTestWStore(t)
	configDir := t.TempDir()
	prevConfigHome := wavebase.ConfigHome_VarCache
	wavebase.ConfigHome_VarCache = configDir
	t.Cleanup(func() { wavebase.ConfigHome_VarCache = prevConfigHome })
	settings := []byte(`{"tab:background": "bg@ocean-depths-deep"}`)
	if err := os.WriteFile(filepath.Join(configDir, "settings.json"), settings, 0600); err != nil {
		t.Fatalf("failed to write settings.json: %v", err)
	}
	ws := &waveobj.Workspace{OID: "ws-3517"}
	if err := wstore.DBInsert(ctx, ws); err != nil {
		t.Fatalf("failed to insert workspace: %v", err)
	}

	tabId, err := CreateTab(ctx, ws.OID, "", true, false)
	if err != nil {
		t.Fatalf("CreateTab failed: %v", err)
	}

	tab, err := wstore.DBMustGet[*waveobj.Tab](ctx, tabId)
	if err != nil {
		t.Fatalf("failed to load created tab: %v", err)
	}
	if got := tab.Meta.GetString(waveobj.MetaKey_TabBackground, ""); got != "bg@ocean-depths-deep" {
		t.Fatalf("tab:background on startup-created tab = %q, want %q", got, "bg@ocean-depths-deep")
	}
}
