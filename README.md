# goda-cmp-ext-dictionary.vim

[日本語](README.ja.md)

> [!NOTE]
> goda-cmp.vim itself is under active development, so the API of this plugin
> may change to follow it.

A source for [goda-cmp.vim](https://github.com/Shougo/goda-cmp.vim) that
completes the words of dictionary files, one word on a line, such as
`/usr/share/dict/words`.

- The files are read once in the background as soon as the source is made,
  when the editor starts, and kept in memory sorted. The words beginning with
  the word before the cursor (ASCII letters and digits), ignoring case, are
  found by a binary search.
- A word in lower case follows the case of what is typed: `Plan` gives
  `Planet`, and `PLan` gives `PLANET`. A word not in lower case, such as
  `Pluto`, is kept as it is.
- Everything runs in the process of goda-cmp, so nothing stops the editor. A
  source written in Lua that runs a command such as fzf for each keystroke
  stops the main loop of Neovim for a few milliseconds each time on macOS.

## Installation

Install it with your plugin manager next to goda-cmp.vim. With
`g:goda#workspace` (goda-pm.vim sets it), `goda#build()` builds your
configuration with the installed plugin. Otherwise, add it to the Go module of
your configuration:

```sh
go get github.com/delphinus/goda-cmp-ext-dictionary.vim
```

## Configuration

In the `main.go` of your configuration:

```go
import (
	"github.com/Shougo/goda-cmp.vim/cmp"

	"github.com/delphinus/goda-cmp-ext-dictionary.vim/ext/source/dictionary"
)

func main() {
	b := cmp.New()
	// ...
	b.AddSource(dictionary.New(dictionary.Params{}))
	b.PatchGlobal(cmp.Config{
		Sources: []string{"around", "buffer", "dictionary"},
		SourceOptions: map[string]cmp.SourceOption{
			// Only after four letters. The source puts the words in the
			// case of what is typed, so ignore case in matching: with
			// smartcase, PLan does not match PLANET.
			"dictionary": {MinAutoCompleteLength: new(4), IgnoreCase: new(true)},
		},
	})
	b.Main()
}
```

### Params

| Field | Default | Description |
|---|---|---|
| `Paths` | `/usr/share/dict/words` | The dictionary files. A file that cannot be read is left out. |
| `MaxCandidates` | 2000 | Caps the words of a request. When more words begin with what is typed, the source is asked again on the next keystroke. |

## License

MIT, see LICENSE.
