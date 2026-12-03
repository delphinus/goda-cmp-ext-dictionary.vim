package dictionary

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Shougo/goda-cmp.vim/cmp"
)

func write(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "words")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func gather(t *testing.T, s cmp.Source, input string) cmp.Gathered {
	t.Helper()
	g, err := s.Gather(context.Background(), nil, &cmp.Context{Input: input})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func words(g cmp.Gathered) []string {
	var ws []string
	for _, it := range g.Items {
		ws = append(ws, it.Word)
	}
	return ws
}

func TestGather(t *testing.T) {
	path := write(t, "zeta\nbeta\nalpha\nAlphabet\nalphanumeric\nalp\n\nalpha\n")
	s := New(Params{Paths: []string{path, filepath.Join(t.TempDir(), "missing")}})
	g := gather(t, s, "see alph")
	if want := []string{"alpha", "Alphabet", "alphanumeric"}; !slices.Equal(words(g), want) || g.Start != len("see ") || g.Incomplete {
		t.Errorf("got %q, start %d, incomplete %v", words(g), g.Start, g.Incomplete)
	}
	// Only ASCII letters and digits make the word.
	if g := gather(t, s, "設定、alpha"); g.Start != len("設定、") || len(g.Items) != 3 {
		t.Errorf("got %q, start %d", words(g), g.Start)
	}
	if g := gather(t, s, "alpha "); len(g.Items) != 0 {
		t.Errorf("after a space: got %q", words(g))
	}
	if g := gather(t, s, "omega"); len(g.Items) != 0 {
		t.Errorf("no word: got %q", words(g))
	}
}

func TestCase(t *testing.T) {
	path := write(t, "alpha\nAlphabet\nalphanumeric\n")
	s := New(Params{Paths: []string{path}})
	if got, want := words(gather(t, s, "Alph")), []string{"Alpha", "Alphabet", "Alphanumeric"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// A word not in lower case is kept as it is.
	if got, want := words(gather(t, s, "ALph")), []string{"ALPHA", "Alphabet", "ALPHANUMERIC"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMaxCandidates(t *testing.T) {
	path := write(t, "ab\nabc\nabd\nabe\n")
	s := New(Params{Paths: []string{path}, MaxCandidates: 2})
	if g := gather(t, s, "ab"); !slices.Equal(words(g), []string{"ab", "abc"}) || !g.Incomplete {
		t.Errorf("got %q, incomplete %v", words(g), g.Incomplete)
	}
	if g := gather(t, s, "abd"); !slices.Equal(words(g), []string{"abd"}) || g.Incomplete {
		t.Errorf("got %q, incomplete %v", words(g), g.Incomplete)
	}
}

func TestGatherCanceled(t *testing.T) {
	s := &source{loaded: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Gather(ctx, nil, &cmp.Context{Input: "x"}); err == nil {
		t.Error("want an error")
	}
}

func TestWithCase(t *testing.T) {
	for _, c := range []struct{ typed, word, want string }{
		{"pl", "planet", "planet"},
		{"Pl", "planet", "Planet"},
		{"PL", "planet", "PLANET"},
		{"P", "planet", "Planet"},
		{"pl", "Pluto", "Pluto"},
		{"PL", "Pluto", "Pluto"},
		{"1a", "1abc", "1abc"},
	} {
		if got := withCase(c.typed, c.word); got != c.want {
			t.Errorf("%q %q: got %q, want %q", c.typed, c.word, got, c.want)
		}
	}
}
