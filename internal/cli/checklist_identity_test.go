package cli

import (
	"strings"
	"testing"
)

func TestChecklistDelete_NameIDCollisionDoesNotDeleteWrongTemplate(t *testing.T) {
	setupChecklistEnv(t)
	svc, db, err := openChecklistService()
	if err != nil {
		t.Fatalf("openChecklistService: %v", err)
	}
	first, err := svc.CreateTemplate("first", []string{"first item"})
	if err != nil {
		db.Close()
		t.Fatalf("CreateTemplate(first): %v", err)
	}
	shadow, err := svc.CreateTemplate(first.ID, []string{"shadow item"})
	if err != nil {
		db.Close()
		t.Fatalf("CreateTemplate(shadow): %v", err)
	}
	db.Close()

	_, stderr, err := runChecklist(t, "delete", first.ID, "--json")
	if err == nil {
		t.Fatal("expected name/ID collision to fail, got nil")
	}
	combined := err.Error() + stderr
	if !strings.Contains(combined, "ambiguous") || !strings.Contains(combined, first.ID) || !strings.Contains(combined, shadow.ID) {
		t.Errorf("error does not describe both collision candidates: %q", combined)
	}
	resetCLIFlags()

	svc, db, err = openChecklistService()
	if err != nil {
		t.Fatalf("reopen service: %v", err)
	}
	defer db.Close()
	templates, err := svc.ListTemplates()
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if len(templates) != 2 {
		t.Errorf("templates after rejected delete = %+v, want both originals", templates)
	}
}
