package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestDemoWithinBudget(t *testing.T) {
	c, err := Curate(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if c.UsedMinutes > c.BudgetMinutes || c.RemainingMinutes != c.BudgetMinutes-c.UsedMinutes {
		t.Fatalf("budget violated: %+v", c)
	}
	if len(c.Program) < 4 || c.CatalogSize != 14 {
		t.Fatalf("program/catalog: %d/%d", len(c.Program), c.CatalogSize)
	}
	for i := 1; i < len(c.Program); i++ {
		if c.Program[i].Year < c.Program[i-1].Year {
			t.Fatal("program not chronological")
		}
	}
	if len(c.DecadesCovered) < 4 || len(c.GenresCovered) < 4 || len(c.CountriesCovered) < 3 {
		t.Fatalf("diversity too low: %v %v %v", c.DecadesCovered, c.GenresCovered, c.CountriesCovered)
	}
	for _, p := range c.Program {
		if !strings.Contains(p.Note, p.Title) || p.Decade != Decade(p.Year) {
			t.Fatalf("bad note/decade: %+v", p)
		}
	}
}

func TestDeterministic(t *testing.T) {
	a, _ := Curate(DemoRequest())
	b, _ := Curate(DemoRequest())
	if !reflect.DeepEqual(a, b) {
		t.Fatal("not deterministic")
	}
	if ChartSVG(DemoRequest()) != ChartSVG(DemoRequest()) {
		t.Fatal("chart not deterministic")
	}
}

func TestGreedyPrefersDiversity(t *testing.T) {
	// Two same-decade/genre/country dramas vs one slightly less important
	// film from a new decade/genre/country: diversity bonus must win a slot.
	req := CurateRequest{BudgetMinutes: 180, Films: []Film{
		{"Alpha", 1950, "D1", "USA", "drama", 90, "good", 9.0},
		{"Beta", 1951, "D2", "USA", "drama", 90, "good", 8.9},
		{"Gamma", 1925, "D3", "France", "comedy", 90, "good", 8.0},
	}}
	c, err := Curate(req)
	if err != nil {
		t.Fatal(err)
	}
	titles := map[string]bool{}
	for _, p := range c.Program {
		titles[p.Title] = true
	}
	if !titles["Alpha"] || !titles["Gamma"] || titles["Beta"] {
		t.Fatalf("diversity pick wrong: %v", titles)
	}
}

func TestGapsAndRestoration(t *testing.T) {
	c, _ := Curate(DemoRequest())
	found1910 := false
	for _, d := range c.MissingDecades {
		if d == 1910 {
			found1910 = true
		}
	}
	if !found1910 {
		t.Fatalf("1910s gap missing: %v", c.MissingDecades)
	}
	hasNoir, hasDoc := false, false
	for _, g := range c.MissingGenres {
		if g == "noir" {
			hasNoir = true
		}
		if g == "documentary" {
			hasDoc = true
		}
	}
	if !hasNoir || !hasDoc {
		t.Fatalf("genre gaps: %v", c.MissingGenres)
	}
	if len(c.RestorationQueue) == 0 || c.RestorationQueue[0].Title != "Nosferatu" {
		t.Fatalf("critical copy must lead queue: %+v", c.RestorationQueue)
	}
	for i := 1; i < len(c.RestorationQueue); i++ {
		if c.RestorationQueue[i].Priority > c.RestorationQueue[i-1].Priority {
			t.Fatal("queue not sorted by priority")
		}
	}
	if len(c.DecadeNotes) != 7 { // 1900s..1960s
		t.Fatalf("decade notes: %d", len(c.DecadeNotes))
	}
}

func TestValidation(t *testing.T) {
	good := Film{"X", 1950, "D", "USA", "drama", 90, "good", 8}
	bad := []CurateRequest{
		{BudgetMinutes: 0, Films: []Film{good}},
		{BudgetMinutes: 100},
		{BudgetMinutes: 100, Films: []Film{{"", 1950, "D", "USA", "drama", 90, "good", 8}}},
		{BudgetMinutes: 100, Films: []Film{{"X", 1800, "D", "USA", "drama", 90, "good", 8}}},
		{BudgetMinutes: 100, Films: []Film{{"X", 1950, "D", "USA", "drama", 0, "good", 8}}},
		{BudgetMinutes: 100, Films: []Film{{"X", 1950, "D", "USA", "drama", 90, "melted", 8}}},
		{BudgetMinutes: 100, Films: []Film{{"X", 1950, "D", "USA", "drama", 90, "good", 11}}},
		{BudgetMinutes: 100, Films: []Film{good, good}},
	}
	for i, r := range bad {
		if _, err := Curate(r); err == nil {
			t.Fatalf("case %d should fail", i)
		}
	}
}

func TestNothingFits(t *testing.T) {
	c, err := Curate(CurateRequest{BudgetMinutes: 10, Films: []Film{{"Long", 1950, "D", "USA", "drama", 300, "good", 9}}})
	if err != nil || len(c.Program) != 0 || c.UsedMinutes != 0 {
		t.Fatalf("empty program expected: %+v %v", c, err)
	}
}
