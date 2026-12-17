package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1340"`) ||
		!strings.Contains(rec.Body.String(), `"porta":13400`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndCurate(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Nosferatu") ||
		!strings.Contains(rec.Body.String(), "restoration_queue") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"budget_minutes":200,"films":[{"title":"X","year":1950,"director":"D","country":"USA","genre":"noir","duration_min":90,"copy_state":"fair","importance":8}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/curate", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"used_minutes":90`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/curate", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/curate", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET curate should 405")
	}
}

func TestTrilingualPage(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	html := rec.Body.String()
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1340-lang")`, `localStorage.setItem("ara1340-lang"`,
		"document.documentElement.lang", "Classic Cinema Curator",
		"Curador de Cinema Clássico", "Curador de Cine Clásico"} {
		if !strings.Contains(html, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	// Same i18n key set in all three dictionaries: each key appears 3 times.
	keys := []string{"nowshowing", "title", "subtitle", "used", "remaining", "catalog",
		"diversity", "meanimp", "program", "gaps", "missingdec", "missinggenre", "thindec",
		"restoration", "try", "tryhint", "curate", "limits", "ok", "err", "min", "copy",
		"imp", "none", "priority", "excellent", "good", "fair", "fragile", "critical"}
	i18n := html[strings.Index(html, "const I18N={"):strings.Index(html, "let lang=")]
	for _, k := range keys {
		if n := strings.Count(i18n, "{"+k+`:"`) + strings.Count(i18n, ","+k+`:"`); n != 3 {
			t.Fatalf("i18n key %s appears %d times, want 3 (en/pt/es)", k, n)
		}
	}
}

func TestTrilingualReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		s := string(raw)
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/logo.svg", "assets/print.png", "assets/grafico.svg", "13400"} {
			if !strings.Contains(s, link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
