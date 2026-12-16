# AGENTS.md

selfish の production code は Gom で書く。`.gom` / `.gomi` が編集元で、生成された `.go` と `*_test.go` はコミットするが直接編集しない。

## Gom を読み書きするとき

- Go 1.27 以上、Gom v0.1.1 を使う。
- `.gom` / `.gomi` を読む・書く前に `gom guide gom-agent-guide/SKILL.md` を読む。設計・レビュー時は `gom guide idiomatic-gom/SKILL.md` も読む。
- API は `gom list` と `gom info <標準ライブラリ名>`、診断は `gom explain <コード>` で確認する。記憶だけで構文を書かない。

セットアップ:

```sh
go install github.com/podhmo/gom/cmd/gom@v0.1.1
export PATH="$(go env GOPATH)/bin:$PATH"
gom version
```

## 検証

- Gom 関連の変更後は `make verify-gom` を実行する。生成・検査対象と再生成手順は `scripts/verify-gom.sh` に合わせる。
- CLI oracle の比較基準は `ef055d0fe6e586e1bbcd1ce8a37ae1616c686d40`。比較元は候補から再ビルドしない。
