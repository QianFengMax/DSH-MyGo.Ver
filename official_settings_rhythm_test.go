package main

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A 1px rule drifts 3px after six rows; test the rendered title positions,
// not an implementation property. PreferenceRow.module.css uses 0.5px.
func TestSettingsPreferenceRowsKeepOfficialStackedRhythm(t *testing.T) {
	a := pluginHomeFixture()
	v := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(564).Children(func() {
			for i := range 7 {
				a.settingsGeneralPreferenceRow(c, settingsNamespaceView{NS: "ui-chat"}, fmt.Sprint(i),
					fmt.Sprintf("Preference %d", i), "Short description", "standard",
					[]settingsGeneralChoice{{"standard", "Standard"}})
			}
		})
	}, 600, 600)
	v.SetLocale("en-US")
	first, ok := v.Find("Preference 0")
	if !ok {
		t.Fatalf("first preference missing: %v", v.Texts())
	}
	for i := 1; i < 7; i++ {
		row, ok := v.Find(fmt.Sprintf("Preference %d", i))
		if !ok {
			t.Fatalf("preference %d missing", i)
		}
		// 16 top + 22 title + 4 gap + 18 description + 16 bottom + .5 rule.
		want := first.Y + float32(i)*76.5
		if math.Abs(float64(row.Y-want)) > .05 {
			t.Fatalf("preference %d starts at %.2f; official stacked rhythm wants %.2f (drift %.2f)", i, row.Y, want, row.Y-want)
		}
	}
}
