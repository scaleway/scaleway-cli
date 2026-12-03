package passwordgenerator_test

import (
	"testing"

	"github.com/scaleway/scaleway-cli/v2/internal/passwordgenerator"
)

func TestResolve(t *testing.T) {
	got, generated, err := passwordgenerator.Resolve("keep-me")
	if err != nil || generated || got != "keep-me" {
		t.Fatalf("Resolve(set): unexpected result (generated=%t, err=%v)", generated, err)
	}

	got, generated, err = passwordgenerator.Resolve("")
	if err != nil || !generated || !isPassword(got) {
		t.Fatalf("Resolve(empty): unexpected result (generated=%t, err=%v)", generated, err)
	}
}

func TestResolvePtr(t *testing.T) {
	existing := "keep-me"
	got, generated, err := passwordgenerator.ResolvePtr(&existing)
	if err != nil || generated || got == nil || *got != "keep-me" {
		t.Fatalf("ResolvePtr existing: unexpected result (generated=%t, err=%v)", generated, err)
	}

	got, generated, err = passwordgenerator.ResolvePtr(nil)
	if err != nil || !generated || got == nil || !isPassword(*got) {
		t.Fatalf("ResolvePtr nil: unexpected result (generated=%t, err=%v)", generated, err)
	}

	empty := ""
	got, generated, err = passwordgenerator.ResolvePtr(&empty)
	if err != nil || !generated || got == nil || !isPassword(*got) {
		t.Fatalf("ResolvePtr empty: unexpected result (generated=%t, err=%v)", generated, err)
	}
}
