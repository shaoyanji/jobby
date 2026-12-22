package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunTickIdempotent(t *testing.T) {
	dir := t.TempDir()
	resumePath := filepath.Join(dir, "resume.json")
	cachePath := filepath.Join(dir, "i18n_cache.json")

	if err := os.WriteFile(resumePath, []byte(`{"basics":{"name":"Test","label":"Engineer"}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// First run creates the cache if absent.
	r1, err := runTick(resumePath, cachePath, false)
	if err != nil {
		t.Fatalf("first tick failed: %v", err)
	}
	if !r1.Changed {
		t.Fatalf("expected first tick to materialize cache (changed=true)")
	}
	b1, err := os.ReadFile(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	info1, err := os.Stat(cachePath)
	if err != nil {
		t.Fatal(err)
	}

	// Second run must change nothing.
	r2, err := runTick(resumePath, cachePath, false)
	if err != nil {
		t.Fatalf("second tick failed: %v", err)
	}
	if r2.Changed {
		t.Fatalf("expected second tick to change nothing (changed=false)")
	}
	if r2.CacheSHA256 != r1.CacheSHA256 {
		t.Fatalf("cache hash drifted: %s != %s", r2.CacheSHA256, r1.CacheSHA256)
	}
	b2, err := os.ReadFile(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(b1) != string(b2) {
		t.Fatalf("cache bytes changed on second tick")
	}
	info2, err := os.Stat(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if !info1.ModTime().Equal(info2.ModTime()) {
		t.Fatalf("cache mtime changed on second tick: %v -> %v", info1.ModTime(), info2.ModTime())
	}
}
