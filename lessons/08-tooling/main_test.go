package main

import "testing"

func TestNormalizeTags(t *testing.T) {
	got := normalizeTags([]string{" Go ", "TEST", "", " Api "})
	if len(got) != 3 || got[0] != "go" || got[2] != "api" {
		t.Fatalf("normalizeTags() = %#v", got)
	}
}

func BenchmarkNormalizeTags(b *testing.B) {
	tags := []string{" Go ", "TEST", "", " Api ", "  JSON "}
	for b.Loop() {
		_ = normalizeTags(tags)
	}
}
