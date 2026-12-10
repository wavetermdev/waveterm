// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

package wconfig

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wavetermdev/waveterm/pkg/wavebase"
)

func writeTestSettings(t *testing.T, contents string) {
	t.Helper()
	configDir := t.TempDir()
	prev := wavebase.ConfigHome_VarCache
	wavebase.ConfigHome_VarCache = configDir
	t.Cleanup(func() { wavebase.ConfigHome_VarCache = prev })
	if err := os.WriteFile(filepath.Join(configDir, "settings.json"), []byte(contents), 0600); err != nil {
		t.Fatalf("failed to write settings.json: %v", err)
	}
}

// Before Start() runs, GetFullConfig must still return the user's settings.
// Startup code (EnsureInitialData -> CheckAndFixWindow -> CreateTab) reads
// "tab:background" before the watcher starts; see issue #3517.
func TestGetFullConfig_BeforeStartReadsFromDisk(t *testing.T) {
	writeTestSettings(t, `{"tab:background": "bg@ocean-depths-deep"}`)
	w := &Watcher{}

	got := w.GetFullConfig().Settings.TabBackground

	if got != "bg@ocean-depths-deep" {
		t.Fatalf("TabBackground before Start() = %q, want %q", got, "bg@ocean-depths-deep")
	}
}

// Once the watcher is initialized, GetFullConfig returns the cached config and
// does not re-read the disk on every call.
func TestGetFullConfig_AfterStartUsesCachedConfig(t *testing.T) {
	writeTestSettings(t, `{"tab:background": "bg@on-disk"}`)
	w := &Watcher{initialized: true}
	w.fullConfig.Settings.TabBackground = "bg@cached"

	got := w.GetFullConfig().Settings.TabBackground

	if got != "bg@cached" {
		t.Fatalf("TabBackground after Start() = %q, want cached %q", got, "bg@cached")
	}
}
