package detect

import (
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/lib/wake"
)

// A model that names its front end runs on it wherever it came from; one that doesn't keeps the rule
// by where it came from.
func TestFrontEndTag(t *testing.T) {
	zserge := wake.Model{Path: "testdata/frontend-zserge.tflite", FromHomeAssistant: true}
	if exactFor(zserge, false) {
		t.Fatal("a Home Assistant word tagged zserge ran on the exact front end")
	}
	if exactFor(zserge, true) {
		t.Fatal("a word tagged zserge ran on the exact front end with the switch on")
	}
	tflm := wake.Model{Path: "testdata/frontend-tflm.tflite"}
	if !exactFor(tflm, false) {
		t.Fatal("an image word tagged tflm ran on the approximate front end")
	}
	// Jarvis build: an untagged Home Assistant word follows this device's exactHA switch (front.go),
	// approximate while it is off, the default; a tagged one ignores the switch.
	defer exactHA.Store(exactHA.Load())
	untagged := wake.Model{Path: "testdata/no-such-file.tflite", FromHomeAssistant: true}
	exactHA.Store(false)
	if exactFor(untagged, false) {
		t.Fatal("an untagged Home Assistant word ran on the exact front end with the switch off")
	}
	if exactFor(zserge, false) {
		t.Fatal("a Home Assistant word tagged zserge followed the switch, not its tag")
	}
	exactHA.Store(true)
	if !exactFor(untagged, false) {
		t.Fatal("an untagged Home Assistant word stayed approximate with the switch on")
	}
	if exactFor(zserge, false) {
		t.Fatal("a Home Assistant word tagged zserge followed the switch on, not its tag")
	}
	exactHA.Store(false)
	if exactFor(wake.Model{Path: "testdata/no-such-file.tflite"}, false) {
		t.Fatal("an untagged image word left the approximate front end")
	}
}
