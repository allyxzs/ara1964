package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler(19640))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	if health["ok"] != true || health["agente"] != "ara1964" || health["porta"] != float64(19640) {
		t.Fatalf("health=%v", health)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("demo status %d", resp.StatusCode)
	}
}

func TestPostMain(t *testing.T) {
	srv := httptest.NewServer(handler(19640))
	defer srv.Close()
	body := strings.NewReader(`{"dish": "pad_thai", "servings": 2, "sweet": 7, "sour": 6, "salty": 6, "hot": 5}`)
	resp, err := http.Post(srv.URL+"/api/balance", "application/json", body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("post status %d", resp.StatusCode)
	}
}

func TestTrilingualPage(t *testing.T) {
	start := strings.Index(paginaHTML, "var I18N=")
	end := strings.Index(paginaHTML, ";\nvar FIELDS")
	if start < 0 || end < 0 {
		t.Fatal("I18N not found")
	}
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(paginaHTML[start+9:end]), &dicts); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "pt", "es"} {
		if len(dicts[lang]) != len(dicts["en"]) {
			t.Fatalf("%s keys differ", lang)
		}
		for k := range dicts["en"] {
			if dicts[lang][k] == "" {
				t.Fatalf("missing %s/%s", lang, k)
			}
		}
	}
	if !strings.Contains(paginaHTML, "localStorage") || !strings.Contains(paginaHTML, `data-lang="es"`) {
		t.Fatal("selector/localStorage missing")
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico not deterministic")
	}
	data, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != graficoSVG() {
		t.Fatal("assets/grafico.svg differs from command output")
	}
}
