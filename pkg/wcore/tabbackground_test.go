// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0
package wcore

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wavetermdev/waveterm/pkg/wavebase"
)

// Reproduces issue #3517: when the only tab is closed, the next launch
// creates a replacement tab from EnsureInitialData -> CheckAndFixWindow ->
// CreateTab, which runs before the config watcher is started. CreateTab takes
// the tab background from getTabBackground(), which must still see the
// "tab:background" from settings.json at that point.
func TestGetTabBackground_BeforeConfigWatcherStart(t *testing.T) {
	configDir := t.TempDir()
	prevConfigHome := wavebase.ConfigHome_VarCache
	wavebase.ConfigHome_VarCache = configDir
	t.Cleanup(func() { wavebase.ConfigHome_VarCache = prevConfigHome })
	settings := []byte(`{"tab:background": "bg@ocean-depths-deep"}`)
	if err := os.WriteFile(filepath.Join(configDir, "settings.json"), settings, 0600); err != nil {
		t.Fatalf("failed to write settings.json: %v", err)
	}

	got := getTabBackground()

	if got != "bg@ocean-depths-deep" {
		t.Fatalf("getTabBackground() before watcher start = %q, want %q", got, "bg@ocean-depths-deep")
	}
}
