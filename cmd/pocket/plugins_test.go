package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPluginCommandsRequireLocalNames(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	src := filepath.Join(home, "source.wasm")
	if err := os.WriteFile(src, []byte("wasm"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := pluginsInstallCmd.Flags().Set("name", "../outside"); err != nil {
		t.Fatal(err)
	}
	defer pluginsInstallCmd.Flags().Set("name", "")
	if err := pluginsInstallCmd.RunE(pluginsInstallCmd, []string{src}); err == nil {
		t.Fatal("accepted a plugin name outside the plugin directory")
	}
}
