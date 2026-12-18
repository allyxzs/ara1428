package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoVerdict(t *testing.T) {
	r, err := checkSuit(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	// battery: (88-20)/12 = 5.67h = 340min < 360 planned -> NO-GO, limiting battery
	if r.LimitingSystem != "battery" || r.EnduranceMin != 340 || r.Verdict != "NO-GO" {
		t.Fatalf("got %+v", r)
	}
}
func TestGoWhenPlenty(t *testing.T) {
	in := demoInput()
	in.PlannedEVAMin = 180
	r, _ := checkSuit(in)
	if r.Verdict != "GO" || r.WarningsCount != 0 {
		t.Fatalf("got %+v", r)
	}
}
func TestWarningsPressureLeak(t *testing.T) {
	in := demoInput()
	in.SuitPressureKPa = 40
	in.LeakKPaPerHour = 0.5
	r, _ := checkSuit(in)
	if r.WarningsCount < 2 {
		t.Fatalf("warnings %v", r.Warnings)
	}
}
func TestValidation(t *testing.T) {
	for _, in := range []SuitInput{{}, {PlannedEVAMin: 60},
		{PlannedEVAMin: 60, Systems: []System{{"x", 101, 1}}},
		{PlannedEVAMin: 60, Systems: []System{{"x", 50, 0}}}} {
		if _, err := checkSuit(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}
func TestChartDeterministic(t *testing.T) {
	if chartSVG() != chartSVG() || !strings.Contains(chartSVG(), "<svg") {
		t.Fatal("chart")
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, s := range []string{`"en"`, `"pt"`, `"es"`, `data-l="en"`, `data-l="pt"`, `data-l="es"`, "localStorage", "ara1428-lang"} {
		if !strings.Contains(paginaHTML, s) {
			t.Fatalf("missing %s", s)
		}
	}
	for _, k := range []string{`"run":`, `"input":`, `"result":`, `"m0":`, `"m1":`, `"m2":`} {
		if strings.Count(paginaHTML, k) != 3 {
			t.Fatalf("key %s count %d", k, strings.Count(paginaHTML, k))
		}
	}
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(b), o) {
				t.Fatalf("%s missing link %s", f, o)
			}
		}
	}
}
