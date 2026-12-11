package main

import (
	"net/http"
	"slices"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestFilterAndHighlight(t *testing.T) {
	s := tcell.NewSimulationScreen("")
	s.Init()
	s.SetSize(120, 40)
	a := &App{s: s, keyword: newLineInput(""), servers: []*Server{
		{"db-mysql-01", "Mysql Master", []string{"alpha"}},
		{"db-pg-01", "postgres", []string{"beta"}},
		{"web-01", "웹 서버", []string{}},
	}}

	for _, r := range "DB  alpha" {
		a.keyword.handle(tcell.NewEventKey(tcell.KeyRune, r, 0))
	}
	a.filter(-1)
	if len(a.filtered) != 1 || a.filtered[0].Host != "db-mysql-01" {
		t.Fatalf("AND filter: got %v", a.filtered)
	}

	a.keyword = newLineInput("서버")
	a.filter(-1)
	if len(a.filtered) != 1 || a.filtered[0].Host != "web-01" {
		t.Fatalf("korean filter: got %v", a.filtered)
	}

	if got := highlight("Mysql-mysql", []string{"sql"}); !slices.Equal(got, []bool{false, false, true, true, true, false, false, false, true, true, true}) {
		t.Fatalf("highlight: %v", got)
	}

	in := newLineInput("abc")
	in.handle(tcell.NewEventKey(tcell.KeyLeft, 0, 0))
	in.handle(tcell.NewEventKey(tcell.KeyBackspace2, 0, 0))
	in.handle(tcell.NewEventKey(tcell.KeyRune, 'X', 0))
	if in.String() != "aXc" || in.cursor != 2 {
		t.Fatalf("lineInput: %q %d", in.String(), in.cursor)
	}

	a.draw() // must not panic with wide runes
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAcceptAllTransport(t *testing.T) {
	var gotAccept string
	rt := acceptAllTransport{roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotAccept = r.Header.Get("Accept")
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})}

	req, _ := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if _, err := rt.RoundTrip(req); err != nil {
		t.Fatal(err)
	}
	if gotAccept != "*/*" {
		t.Fatalf("default Accept: got %q, want %q", gotAccept, "*/*")
	}

	req2, _ := http.NewRequest(http.MethodGet, "https://example.com", nil)
	req2.Header.Set("Accept", "application/json")
	if _, err := rt.RoundTrip(req2); err != nil {
		t.Fatal(err)
	}
	if gotAccept != "application/json" {
		t.Fatalf("explicit Accept: got %q, want %q", gotAccept, "application/json")
	}
}

func TestExtractCSRFAndParseTags(t *testing.T) {
	html := `<head><meta name="_csrf" content="tok-123_abc"/></head>`
	if got := extractCSRF(html); got != "tok-123_abc" {
		t.Fatalf("extractCSRF: got %q", got)
	}
	if got := parseTags("API,BETA,KR1"); !slices.Equal(got, []string{"API", "BETA", "KR1"}) {
		t.Fatalf("parseTags comma: got %v", got)
	}
	if got := parseTags("a, b  c"); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("parseTags mixed: got %v", got)
	}
}
