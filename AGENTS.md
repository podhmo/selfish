# AGENTS.md

selfish の production code は Gom で書く。`.gom` / `.gomi` が編集元で、生成された `.go` / `*_test.go` はコミットするが直接編集しない。

## Gom

- Go 1.27 以上。`go install github.com/podhmo/gom/cmd/gom@v0.2.0` で Gom v0.2.0 を入れ、`gom version` で確認する。positive-only regeneration後は v0.2.0 未満で再生成しない。
- `.gom` / `.gomi` の前に `gom guide gom-agent-guide/SKILL.md`、設計・レビュー時は `gom guide idiomatic-gom/SKILL.md` を読む。
- API は `gom list` / `gom info`、診断は `gom explain` で確認し、記憶だけで構文を書かない。

## 検証

- Gom 関連の変更後は `make verify-gom`。対象と再生成手順は `scripts/verify-gom.sh` を見る。
- CLI oracle の比較基準は `ef055d0fe6e586e1bbcd1ce8a37ae1616c686d40`。比較元は候補から再ビルドしない。
