package lucideicons

import "testing"

func TestCatalogHasAllLucideIconsAndParses(t *testing.T) {
	cat := Catalog()
	if len(cat) != 2537 || Count() != 2537 {
		t.Fatalf("catalog has %d icons (Count %d), want all 2537 Lucide icons", len(cat), Count())
	}
	ids := map[string]bool{}
	labels := map[string]bool{}
	for _, ic := range cat {
		if ic.ID == "" || ic.Label == "" {
			t.Errorf("incomplete icon: %+v", ic)
		}
		if ids[ic.ID] {
			t.Errorf("duplicate icon id %q", ic.ID)
		}
		if labels[ic.Label] {
			t.Errorf("duplicate icon label %q", ic.Label)
		}
		ids[ic.ID], labels[ic.Label] = true, true
		if Lookup(ic.ID) == nil {
			t.Errorf("icon %q did not parse", ic.ID)
		}
		if got := LabelForID(ic.ID); got != ic.Label {
			t.Errorf("LabelForID(%q) = %q, want %q", ic.ID, got, ic.Label)
		}
	}
	if Lookup("does-not-exist") != nil {
		t.Error("unknown icon id should return nil")
	}
	for _, id := range []string{"activity", "code", "globe", "rocket", "zap", "trash-2"} {
		if Lookup(id) == nil {
			t.Errorf("common Lucide icon %q missing", id)
		}
	}
}

func TestHumanizeID(t *testing.T) {
	cases := map[string]string{
		"arrow-up-0-1": "Arrow Up 0 1",
		"a-arrow-down": "A Arrow Down",
		"zap":          "Zap",
	}
	for id, want := range cases {
		if got := HumanizeID(id); got != want {
			t.Errorf("HumanizeID(%q) = %q, want %q", id, got, want)
		}
	}
	if got := LabelForID("does-not-exist"); got != "Does Not Exist" {
		t.Errorf("LabelForID unknown = %q", got)
	}
}
