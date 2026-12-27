package app

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestEscSeqPrintLayoutBackground(t *testing.T) {
	esc := languageByToken("EscSeq")
	if esc == nil {
		t.Fatal("EscSeq language not registered")
	}
	boldLine := "\x1b[44;33;1mbold"
	layout, err := layoutPrintDocument(boldLine+"\n", bodyGeometry(400, 200), syntheticPrintMetrics(11), printOptions{Language: esc})
	if err != nil || len(layout.Pages) == 0 || len(layout.Pages[0]) == 0 {
		t.Fatalf("EscSeq print layout failed: %v", err)
	}
	spans := layout.Pages[0][0].Spans
	foundPrintBG := false
	for _, sp := range spans {
		if sp.Text == "bold" && sp.Kind == editor.TokenOperator && sp.HasBackground && sp.Background == 0x0000ff {
			foundPrintBG = true
		}
	}
	if !foundPrintBG {
		t.Errorf("EscSeq print spans = %+v, want bold TokenOperator on blue #0000ff background", spans)
	}
}
