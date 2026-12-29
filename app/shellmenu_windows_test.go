//go:build windows

package app

import (
	"fmt"
	"os"
	"testing"
)

func TestClearUserChoiceRemovesLegacyAndLatestKeys(t *testing.T) {
	ext := fmt.Sprintf("mygopadtest%d", os.Getpid())
	base := fileExtKey(ext)
	defer regDeleteShellTree(base) // cleanup even if assertions fail

	if err := regSetShellString(base+`\UserChoice`, "ProgId", "Other.Editor"); err != nil {
		t.Fatal(err)
	}
	if err := regSetShellString(base+`\UserChoice`, "Hash", "legacyhash"); err != nil {
		t.Fatal(err)
	}
	if err := regSetShellString(base+`\UserChoiceLatest`, "Hash", "newhash"); err != nil {
		t.Fatal(err)
	}
	if err := regSetShellString(base+`\UserChoiceLatest\ProgId`, "ProgId", "Other.Editor"); err != nil {
		t.Fatal(err)
	}
	if got := userChoiceProgID(ext); got != "Other.Editor" {
		t.Fatalf("userChoiceProgID = %q, want Other.Editor", got)
	}
	if err := clearUserChoice(ext); err != nil {
		t.Fatalf("clearUserChoice: %v", err)
	}
	if got := userChoiceProgID(ext); got != "" {
		t.Errorf("UserChoice remained after clear: %q", got)
	}
	if v, found, err := regGetShellString(base+`\UserChoice`, "ProgId"); err != nil || found {
		t.Errorf("UserChoice ProgId still present: value=%q found=%v err=%v", v, found, err)
	}
	if v, found, err := regGetShellString(base+`\UserChoiceLatest\ProgId`, "ProgId"); err != nil || found {
		t.Errorf("UserChoiceLatest ProgId still present: value=%q found=%v err=%v", v, found, err)
	}
	if err := clearUserChoice(ext); err != nil {
		t.Errorf("clearing an absent UserChoice should succeed: %v", err)
	}
}
