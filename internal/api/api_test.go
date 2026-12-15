package api

import "testing"

func TestResolveBookURL(t *testing.T) {
	want := BookRef{Book: 42, Chapter: 66563, Section: 66565}
	for _, raw := range []string{
		"https://app.minlaering.dk/bog/42/kapitel/66563/sektion/66565",
		"https://app.minlaering.dk/bog/42/kapitel/66563/sektion/66565/",
		"https://api.minlaering.dk/schools/1281/books/42/chapters/66563/sections/66565",
	} {
		if got := ResolveBookURL(raw); got != want {
			t.Errorf("ResolveBookURL(%q) = %+v, want %+v", raw, got, want)
		}
	}
	for _, raw := range []string{
		"",
		"https://app.minlaering.dk/opgavesaet/208?homeworkId=430896",
		"https://app.minlaering.dk/bog/42/kapitel/66563",
	} {
		if got := ResolveBookURL(raw); !got.IsZero() {
			t.Errorf("ResolveBookURL(%q) = %+v, want zero", raw, got)
		}
	}
}

func TestResolveURLIgnoresBookRoute(t *testing.T) {
	a, h, err := ResolveURL("https://app.minlaering.dk/bog/42/kapitel/66563/sektion/66565")
	if err != nil || a != 0 || h != 0 {
		t.Fatalf("ResolveURL(book) = %d, %d, %v; want 0, 0, nil", a, h, err)
	}
}
