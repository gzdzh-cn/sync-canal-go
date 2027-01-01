package main

import (
	"testing"

	"sync-canal-go/internal/cmd"
)

func TestMainPackageBuildsWithPackedImport(t *testing.T) {
	if cmd.Main.Name == "" {
		t.Fatal("expected cmd.Main.Name to be non-empty")
	}
}
