package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	res, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 4 || res.Metrics[0].Value != 120 {
		t.Fatalf("unexpected demo: %+v", res.Metrics)
	}
	if res.Verdict != "caution" {
		t.Fatalf("verdict = %s", res.Verdict)
	}
}

func TestAngleAndPoint(t *testing.T) {
	if AngleBetween(350, 10) != 20 || AngleBetween(0, 180) != 180 {
		t.Fatal("angle math wrong")
	}
	if p, _ := PointOfSail(30); p != "close-hauled" {
		t.Fatal(p)
	}
	if p, _ := PointOfSail(170); p != "run" {
		t.Fatal(p)
	}
}

func TestWindLimitNoGo(t *testing.T) {
	in := DemoInput()
	in.MaxWindKn = 15
	res, _ := Analyze(in)
	if res.Verdict != "no_go" {
		t.Fatalf("verdict = %s", res.Verdict)
	}
}

func TestErrors(t *testing.T) {
	if _, err := Analyze(PlanInput{}); err == nil {
		t.Fatal("empty input accepted")
	}
	in := DemoInput()
	in.Legs[0].DistanceNM = -1
	if _, err := Analyze(in); err == nil {
		t.Fatal("negative distance accepted")
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "ARA 1824") {
		t.Fatal("chart not deterministic")
	}
}

func TestExampleFile(t *testing.T) {
	raw, err := os.ReadFile("exemplo/passagem.json")
	if err != nil {
		t.Fatal(err)
	}
	var in PlanInput
	if err := json.Unmarshal(raw, &in); err != nil {
		t.Fatal(err)
	}
	if _, err := Analyze(in); err != nil {
		t.Fatal(err)
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", "ara1824-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "analyze", "demo", "results", "limits"} {
		re := regexp.MustCompile(`"` + key + `":`)
		if got := len(re.FindAllString(pageHTML, -1)); got != 3 {
			t.Fatalf("key %s appears %d times", key, got)
		}
	}
}

func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}

func TestHealthAndPlanAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":18240`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	body, _ := json.Marshal(DemoInput())
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(string(body))))
	if rec.Code != 200 {
		t.Fatalf("plan: %d %s", rec.Code, rec.Body.String())
	}
	_ = http.MethodGet
}
