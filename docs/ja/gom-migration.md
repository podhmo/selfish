# selfish の Gom 移行メモ

対象 Issue: <https://github.com/podhmo/selfish/issues/42>

## 比較基準

- 調査基準 SHA: `ef055d0fe6e586e1bbcd1ce8a37ae1616c686d40`
- 比較オラクル: `scripts/compare-cli.sh` が上記 SHA を一時ディレクトリへ `git archive` で展開し、候補とは別にビルドする
- Go: `go1.27.1 linux/amd64`
- Gom: `github.com/podhmo/gom v0.1.0` (`go install github.com/podhmo/gom/cmd/gom@v0.1.0`)
- 既存テストの事前失敗: `TestNewGist/readme_with_title`。小文字 `readme.md` の fixture がなく、ファイルが skip されて description が空だった
- テスト修正: 大文字・小文字それぞれを独立した一時ディレクトリに作り、両方で `# Readme` の抽出を確認する

初期検証:

```sh
go test ./...
./scripts/compare-cli.sh
```

比較 harness は `SELFISH_COMPARE_BASELINE` と `SELFISH_COMPARE_CANDIDATE` がない通常の `go test ./...` では skip する。終了コード、stdout、stderr、HTTP method/path/body、git 実行履歴、ファイル状態を比較する。時刻、一時パス、argv[0]、`pkg/errors` の `%+v` が出すビルド由来のスタックフレームだけを正規化し、HTTP body は JSON として canonicalize する。

現在の比較ケース:

| ケース | 観測点 |
| --- | --- |
| text 複数、空白・日本語を含む名前、README、空・存在しないファイル | POST body、basename、タイトル、skip 警告 |
| 引数なし | 現行どおり create へ進むこと |
| alias + 履歴あり + text あり / なし | PATCH `/gists/abc`、または `empty, skipped` |
| alias + `--delete` あり / 履歴なし | DELETE `/gists/abc`、または not found で終了 1 |
| binary、text 混在、5 MiB 超過 | binary 判定、git 実行順 |
| 環境変数 `CLIENT` / `SILENT` / `ALIAS` | 明示フラグがない場合の env 適用 |
| 不正な `--client`、`--help` | usage と終了コード |

未カバー: 5 MiB 丁度、git 各段階の失敗、応答項目欠損、`ENV_PREFIX`、履歴 CSV の読み取り・保存失敗。fake transport が空 JSON を返す現行仕様では、gist ID や URL を含む応答の分岐は別途 fake を拡張する必要がある。

## 移植対応表

調査時点の本体 Go は 14 ファイル (`git ls-files '*.go' ':!*_test.go'`)。検証専用の Go テストは移行対象に数えない。

| 元の Go | 機能 | 移植先 | 状況 |
| --- | --- | --- | --- |
| `pkg/commithistory/timeutil/time.go` | RFC3339 のテスト補助 | `pkg/commithistory/timeutil/time.gom` | Gom 化済み。CLI 比較通過 |
| `pkg/commithistory/history/load.go` | CSV 履歴の検索 | `pkg/commithistory/history/load.gom` | Gom 化済み。CLI 比較通過 |
| `pkg/commithistory/history/save.go` | 履歴の追記保存 | `pkg/commithistory/history/save.gom` | Gom 化済み。CLI 比較通過 |
| `pkg/commithistory/history/api.go` | load/save API と EOF 判定 | `pkg/commithistory/history/api.gom` | Gom 化済み。`Parsable` / `Unparsable` interface は未移行 |
| `pkg/commithistory/commit.go` | Commit の CSV 変換 | `pkg/commithistory/commit.gom` | `history.Commit` への alias として Gom 化済み |
| `pkg/commithistory/config.go` | 設定パス解決と JSON 読み書き | `pkg/commithistory/config.gom` | Gom 化済み。公開関数型の互換性に残件 |
| `pkg/commithistory/api.go` | commithistory API、dry-run | `pkg/commithistory/api.gom` | Gom 化済み。variadic `New` は未互換 |
| `internal/config.go` | CLI 設定、ClientType、alias 解決 | `internal/config.gom` | 未着手 |
| `internal/model.go` | Gist 作成モデル、README タイトル | `internal/model.gom` | 未着手 |
| `internal/fake_transport.go` | HTTP fake transport | `internal/fake_transport.gom` | 未着手 |
| `internal/client.go` | go-github/v93 への create/update/delete | `internal/client.gom` | 未着手 |
| `internal/app.go` | App 組み立て、履歴反映、browser 起動 | `internal/app.gom` | 未着手 |
| `internal/debug_print.go` | debug JSON 出力 | `internal/debug_print.gom` | 未着手 |
| `main.go` | CLI、走査、binary/git 処理、終了処理 | `main.gom` | 未着手 |

各パッケージの `.gomi` は移植時に追加する。生成 Go、テスト用生成 Go、`.gom` / `.gomi`、go.mod / go.sum は同じ PR に入れる。

## 移行段階の記録

### 1. 比較基準を作る

- 再現条件: Go 1.27.1、Gom v0.1.0、Linux、基準 `ef055d0fe6e586e1bbcd1ce8a37ae1616c686d40`
- うまくいった点: 既存テストの失敗を fixture 生成だけの修正に分けられた。基準バイナリ同士では比較が安定し、比較器への意図的な差分注入は検出できた
- うまくいかなかった点: fake transport が常に空 JSON を返すため、ID・URL・CreatedAt を含む成功応答の分岐は現行 fake のままでは実用的に検査できない
- 不備・落とし穴と迂回策: HTTP body の map 順は実行ごとに変わり得るため、raw dump ではなく JSON canonicalize 後に比較する。`pkg/errors` の `%+v` はソースパスを含むためフレーム行だけを除外する
- Gom への提案: まだなし
- 根拠: `scripts/compare-cli.sh`、`cliverify/compare_test.go`
- 未検証: 上記「未カバー」のケース

### 2. 履歴管理を移す

- 再現条件: Go 1.27.1、Gom v0.1.0、候補コミット `b7797cc`、基準 `ef055d0fe6e586e1bbcd1ce8a37ae1616c686d40`
- うまくいった点: `pkg/commithistory/timeutil`、`pkg/commithistory/history`、`pkg/commithistory` を Gom 化し、`make test` / `go test ./...` / `./scripts/compare-cli.sh` が通った。`i_d` のような snake case は生成 Go の `ID` に対応し、`@method(Parse)` は `Parse([]string) error` の Go method surface を作れた。単一 `error` を返す公開関数は、内部を `Result` で書き、公開境界で `GoError` + nil へ落とす形で Go と同じシグネチャにできた
- うまくいかなかった点: Gom v0.1.0 では Go interface の宣言、variadic な Go 関数型、Go 側ゼロ引数関数、package-level function の Go 多値戻り値を直接作れない。このため `history.Parsable` / `Unparsable`、`New(name, ops ...)`、`DefaultConfigDir() (string, error)` の完全な公開 API 互換は未達。1 フィールド record が pointer underlying に潰れると `@method` の receiver に使えないため、`API` は `Config` への alias に倒した。`Commit` は `history` へ移し、`commithistory.Commit` は alias になっている
- 不備・落とし穴と迂回策: `@method` の receiver は型名の前に置かず `fn (recv: Type) name` の順に書く。`String + String` はなく interpolation を使う。`Go.fn1 f` は変換だけを行い、呼び出しは `(Go.fn1 f) x` と分ける。`default` は field 名に使えないため `default_` と書くと生成 Go では `Default` になる。scope 内の `defer_err` は cleanup error を `Ok` のときだけ合成するため、Go の named return を上書きする defer と完全には一致しない
- Gom への提案: Go exact API compatibility が必要な境界向けに、(1) Go interface 宣言、(2) variadic func type と呼び出し、(3) ゼロ引数 Go 関数 emit、(4) package-level function の多値戻り値 emit、(5) embedded field 相当の record 表現、(6) initialism を保持する field 指定、を分けて検討したい。いずれも利用頻度は移行境界では高いが、idiomatic な新規コードでは不要な可能性がある
- 根拠: `pkg/commithistory/**/*.gom`、`pkg/commithistory/**/*.go`、`./scripts/compare-cli.sh` の成功
- 未検証: 履歴保存失敗、CSV 読み取り失敗、alias 複数行の詳細な順序。公開 Go API の compile compatibility は variadic / interface / zero-arg / multi-return の箇所で意図的に未達

## 最終評価の下書き

全面移行は未達。手書き Go の本体実装は現時点で 7 件残っている（`internal/*.go` 6 件と `main.go`）。
