package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Body.String() != `{"ok":true,"agente":"ara1716","porta":17160}` {
		t.Fatalf("health %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan",
		strings.NewReader(`{"duration_min":20,"level":1,"focus":"calm"}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"poses"`) {
		t.Fatalf("plan %d %s", rec.Code, rec.Body.String())
	}
}

func TestTrilingual(t *testing.T) {
	start := strings.Index(paginaHTML, "const I18N = ")
	end := strings.Index(paginaHTML[start:], ";\n")
	var i18n map[string]map[string]string
	if err := json.Unmarshal([]byte(paginaHTML[start+len("const I18N = "):start+end]), &i18n); err != nil {
		t.Fatal(err)
	}
	keys := func(lang string) []string {
		ks := make([]string, 0, len(i18n[lang]))
		for k := range i18n[lang] {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		return ks
	}
	en, pt, es := keys("en"), keys("pt"), keys("es")
	if len(en) < 50 || strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("i18n keys differ en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage"} {
		if !strings.Contains(paginaHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "README.es.md") {
			t.Fatalf("readme %s: %v", f, err)
		}
	}
}
