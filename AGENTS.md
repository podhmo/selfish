# AGENTS.md

このリポジトリでは selfish を Go から Gom へ段階的に移行する。対象 Issue: <https://github.com/podhmo/selfish/issues/42>

## Gom を読み書きするとき

- Go 1.27 以上、Gom v0.1.0 を使う。
- `.gom` / `.gomi` を読む・書く前に `gom guide gom-agent-guide/SKILL.md` を読む。設計・レビュー時は `gom guide idiomatic-gom/SKILL.md` も読む。
- API は `gom list` と `gom info <標準ライブラリ名>`、診断は `gom explain <コード>` で確認する。記憶だけで構文を書かない。

セットアップ:

```sh
go install github.com/podhmo/gom/cmd/gom@v0.1.0
export PATH="$(go env GOPATH)/bin:$PATH"
go version -m "$(command -v gom)"
```

## 生成物と検証

- `.gom` / `.gomi` が編集元。生成された `.go` と `*_test.go` はコミットするが、直接編集しない。
- 生成・検査対象と再生成手順は `docs/ja/gom-migration.md` の対応表に合わせる。
- 変更後は `make test` と `./scripts/compare-cli.sh` を実行する。Gom 対象が増えたら `gom fmt --check`、`gom check`、`gom test`、クリーンな checkout での `go install ./...` も確認する。
- 比較基準は Issue に固定された SHA `ef055d0fe6e586e1bbcd1ce8a37ae1616c686d40`。比較元は候補から再ビルドしない。
