package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestDemoKPIs(t *testing.T) {
	s := demo()
	if s.KPIs != [4]string{"7", "2.57", "6.21", "7"} {
		t.Fatalf("kpis %v", s.KPIs)
	}
	if s.NoteKey != "note_rest" || s.SupportDays != 4 {
		t.Fatalf("note/support %s %d", s.NoteKey, s.SupportDays)
	}
	if len(s.Upcoming) != 1 || !strings.Contains(s.Upcoming[0], "Birthday in 19d") {
		t.Fatalf("upcoming %v", s.Upcoming)
	}
}
func TestStreakGap(t *testing.T) {
	s, err := analyzeJSON(`{"checkins":[{"date":"2026-12-10","mood":3,"energy":3,"sleep_h":7,"support":true},{"date":"2026-12-17","mood":3,"energy":3,"sleep_h":7,"support":true}]}`)
	if err != nil || s.Streak != 1 || s.NoteKey != "note_steady" {
		t.Fatalf("%+v %v", s, err)
	}
}
func TestConnectNote(t *testing.T) {
	s, _ := analyzeJSON(`{"checkins":[{"date":"2026-12-17","mood":3,"energy":3,"sleep_h":8,"support":false}]}`)
	if s.NoteKey != "note_connect" {
		t.Fatal(s.NoteKey)
	}
}
func TestValidation(t *testing.T) {
	for _, bad := range []string{`{}`, `{"checkins":[]}`,
		`{"checkins":[{"date":"17/12/2026","mood":3,"energy":3,"sleep_h":7}]}`,
		`{"checkins":[{"date":"2026-12-17","mood":9,"energy":3,"sleep_h":7}]}`,
		`{"checkins":[{"date":"2026-12-17","mood":3,"energy":3,"sleep_h":30}]}`} {
		if _, err := analyzeJSON(bad); err == nil {
			t.Fatalf("expected error for %s", bad)
		}
	}
}
func TestEndpoints(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":11800`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Birthday") {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/review", strings.NewReader(demoJSON)))
	if rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/review", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if grafico(demo()) != grafico(demo()) || !strings.Contains(grafico(demo()), "ARA 1180") {
		t.Fatal("grafico")
	}
}
func i18nKeys(lang string) []string {
	start := strings.Index(pageHTML, lang+":{") + len(lang) + 2
	seg := pageHTML[start:]
	if end := strings.Index(seg, "},"); end >= 0 {
		seg = seg[:end]
	}
	re := regexp.MustCompile(`(?m)(?:^|,)([a-zA-Z0-9_]+):"`)
	seen := map[string]bool{}
	keys := []string{}
	for _, m := range re.FindAllStringSubmatch(seg, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			keys = append(keys, m[1])
		}
	}
	sort.Strings(keys)
	return keys
}
func TestTrilingualPage(t *testing.T) {
	en, pt, es := i18nKeys("en"), i18nKeys("pt"), i18nKeys("es")
	if len(en) < 15 {
		t.Fatalf("keys %v", en)
	}
	if strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("key mismatch en=%v pt=%v es=%v", en, pt, es)
	}
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1180-lang")||"en"`, `localStorage.setItem("ara1180-lang"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("missing %s", needle)
		}
	}
}
func TestTrilingualReadmes(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{"README.pt-BR.md", "README.es.md", "does not replace", "assets/demo.gif"} {
		if !strings.Contains(string(en), needle) {
			t.Fatalf("README.md missing %s", needle)
		}
	}
	pt, _ := os.ReadFile("README.pt-BR.md")
	if !strings.Contains(string(pt), "Não substitui") {
		t.Fatal("pt disclaimer")
	}
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(es), "No sustituye") {
		t.Fatal("es disclaimer")
	}
}
