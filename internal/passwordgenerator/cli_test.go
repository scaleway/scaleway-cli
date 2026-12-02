package passwordgenerator_test

import (
	"testing"

	"github.com/scaleway/scaleway-cli/v2/internal/passwordgenerator"
)

func TestResolve(t *testing.T) {
	got, err := passwordgenerator.Resolve("keep-me")
	if err != nil || got != "keep-me" {
		t.Fatalf("Resolve(set): got %q err %v", got, err)
	}

	got, err = passwordgenerator.Resolve("")
	if err != nil || !isPassword(got) {
		t.Fatalf("Resolve(empty): got %q err %v", got, err)
	}
}

func TestResolvePtr(t *testing.T) {
	existing := "keep-me"
	got, err := passwordgenerator.ResolvePtr(&existing)
	if err != nil || got == nil || *got != "keep-me" {
		t.Fatalf("ResolvePtr existing: got %v err %v", got, err)
	}

	got, err = passwordgenerator.ResolvePtr(nil)
	if err != nil || got == nil || !isPassword(*got) {
		t.Fatalf("ResolvePtr nil: got %v err %v", got, err)
	}

	empty := ""
	got, err = passwordgenerator.ResolvePtr(&empty)
	if err != nil || got == nil || !isPassword(*got) {
		t.Fatalf("ResolvePtr empty: got %v err %v", got, err)
	}
}
