// Package dictionary is a source "dictionary" for goda-cmp.vim that completes
// the words of dictionary files, one word on a line, such as
// /usr/share/dict/words.
//
// The files are read once in the background when the source is made, as the
// editor starts, and kept in memory sorted, so that the words beginning with
// the word before the cursor, ignoring case, are found by a binary search. A
// word in lower case follows the case of what is typed: "Plan" gives
// "Planet", "PLan" gives "PLANET".
//
// The source runs in the process of goda-cmp, so none of this stops the
// editor. A source written in Lua that runs a command such as fzf for each
// keystroke stops the main loop of Neovim for a few milliseconds each time on
// macOS.
package dictionary

import (
	"bufio"
	"context"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/Shougo/goda-cmp.vim/cmp"
	"github.com/Shougo/goda.vim/sdk"
)

// Params configures the source.
type Params struct {
	// Paths are the dictionary files. Default /usr/share/dict/words. A file
	// that cannot be read is left out.
	Paths []string
	// MaxCandidates caps the words of a request (default 2000). When more
	// words begin with what is typed, the source is asked again on the next
	// keystroke (Gathered.Incomplete).
	MaxCandidates int
}

type entry struct {
	// key is word in lower case, which the entries are sorted by.
	key, word string
}

type source struct {
	p Params

	once    sync.Once
	loaded  chan struct{}
	entries []entry
}

// New returns the source "dictionary". It starts reading the files in the
// background.
func New(p Params) cmp.Source {
	if p.Paths == nil {
		p.Paths = []string{"/usr/share/dict/words"}
	}
	if p.MaxCandidates <= 0 {
		p.MaxCandidates = 2000
	}
	s := &source{p: p, loaded: make(chan struct{})}
	go func() {
		s.entries = load(p.Paths)
		close(s.loaded)
	}()
	return s
}

func (*source) Name() string { return "dictionary" }

var wordBefore = regexp.MustCompile(`[A-Za-z0-9]*$`)

// prefixStart returns the byte offset in input where the word before the
// cursor starts: ASCII letters and digits.
func prefixStart(input string) int {
	return wordBefore.FindStringIndex(input)[0]
}

// CompletePosition is where the word before the cursor starts.
func (*source) CompletePosition(_ context.Context, _ sdk.Host, c *cmp.Context) int {
	return prefixStart(c.Input)
}

// Gather returns the words beginning with the word before the cursor,
// ignoring case. The first Gather waits for the files to be read.
func (s *source) Gather(ctx context.Context, _ sdk.Host, c *cmp.Context) (cmp.Gathered, error) {
	start := prefixStart(c.Input)
	g := cmp.Gathered{Start: start}
	typed := c.Input[start:]
	if typed == "" {
		return g, nil
	}
	select {
	case <-s.loaded:
	case <-ctx.Done():
		return g, context.Cause(ctx)
	}
	key := strings.ToLower(typed)
	i, _ := slices.BinarySearchFunc(s.entries, key, func(e entry, k string) int {
		return strings.Compare(e.key, k)
	})
	for ; i < len(s.entries) && strings.HasPrefix(s.entries[i].key, key); i++ {
		if len(g.Items) == s.p.MaxCandidates {
			g.Incomplete = true
			break
		}
		g.Items = append(g.Items, cmp.Item{Word: withCase(typed, s.entries[i].word)})
	}
	return g, nil
}

// withCase returns word in the case of typed when word is in lower case: the
// first letter in upper case when typed begins with one, and all the letters
// when typed begins with two.
func withCase(typed, word string) string {
	if strings.ToLower(word) != word {
		return word
	}
	r1, n := utf8.DecodeRuneInString(typed)
	if !unicode.IsUpper(r1) {
		return word
	}
	if r2, _ := utf8.DecodeRuneInString(typed[n:]); unicode.IsUpper(r2) {
		return strings.ToUpper(word)
	}
	f, m := utf8.DecodeRuneInString(word)
	return string(unicode.ToUpper(f)) + word[m:]
}

// load reads the words of the files, and sorts them by their lower case. A
// word in two files, or twice in one, is kept once.
func load(paths []string) []entry {
	seen := map[string]bool{}
	var es []entry
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			w := strings.TrimSpace(sc.Text())
			if w == "" || seen[w] {
				continue
			}
			seen[w] = true
			es = append(es, entry{key: strings.ToLower(w), word: w})
		}
		f.Close()
	}
	slices.SortFunc(es, func(a, b entry) int {
		if c := strings.Compare(a.key, b.key); c != 0 {
			return c
		}
		return strings.Compare(a.word, b.word)
	})
	return es
}

var (
	_ cmp.Source             = (*source)(nil)
	_ cmp.CompletePositioner = (*source)(nil)
)
