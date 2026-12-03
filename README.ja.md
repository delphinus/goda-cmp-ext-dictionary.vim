# goda-cmp-ext-dictionary.vim

[English](README.md)

> [!NOTE]
> goda-cmp.vim 自体が開発の途中のため、それに合わせてこのプラグインの API も変わることがあります。

[goda-cmp.vim](https://github.com/Shougo/goda-cmp.vim) 用のソース。`/usr/share/dict/words` のような、1 行に 1 語の辞書のファイルにある語を補完する。

- ソースが作られた時点 (エディタの起動時) に、裏でファイルを 1 回だけ読み、並べてメモリに置く。カーソルの前の語 (ASCII の英字と数字) で始まる語を、大文字と小文字を区別せずに二分探索で引く。
- 小文字だけの語は、打った語の大文字に合わせる。`Plan` なら `Planet`、`PLan` なら `PLANET` になる。`Pluto` のように小文字だけでない語はそのまま。
- どれも goda-cmp のプロセスの中で動くので、エディタは止まらない。Lua で書いたソースが 1 文字ごとに fzf などのコマンドを起動すると、macOS では、そのたびに Neovim のメインループが数ミリ秒止まる。

## インストール

プラグインマネージャで goda-cmp.vim と一緒に入れる。`g:goda#workspace` があれば (goda-pm.vim が設定する)、`goda#build()` は入れたプラグインで設定をビルドする。そうでなければ、設定の Go のモジュールに足す:

```sh
go get github.com/delphinus/goda-cmp-ext-dictionary.vim
```

## 設定

設定の `main.go` で:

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
			// 4 文字打ってから出す。大文字と小文字はソースが打った語に合わせ
			// るので、一致を見るときは区別しない。区別すると (smartcase)、
			// PLan は PLANET と一致しない。
			"dictionary": {MinAutoCompleteLength: new(4), IgnoreCase: new(true)},
		},
	})
	b.Main()
}
```

### Params

| フィールド | 既定値 | 説明 |
|---|---|---|
| `Paths` | `/usr/share/dict/words` | 辞書のファイル。読めないファイルは飛ばす。 |
| `MaxCandidates` | 2000 | 1 回に返す語の上限。打った語で始まる語がこれより多いときは、次の 1 文字でもう一度ソースに聞く。 |

## ライセンス

MIT。LICENSE を参照。
