# CLAUDE.md

このファイルは、このリポジトリで作業する Claude Code (claude.ai/code) にガイダンスを提供します。

## 方針

機能完成済みのメンテナンスフォーク。バグ修正が中心。次の 2 つは例外として行う。

- 既存の生成結果を変えない、診断・エラーメッセージの改善(例: `no provider found` の `hint:` 行)
- Go の言語機能への追従(例: ジェネリックな型への対応)

API を増やす新機能の提案・実装は行わない。

## コマンド(Docker 必須)

テスト・ビルド・lint は必ず Docker コンテナ内で実行する(ローカルの Go は使わない)。コンテナは `make up` で起動。

```bash
make test          # コンテナ内で internal/runtests.sh(CI と同じ test -race / vet / gofmt -s / 依存関係リスト確認。コンテナ起動済みが前提)
make test-full     # Docker 起動→make test 相当→停止まで一発実行(常駐コンテナも停止する点に注意)
make lint          # コンテナ内で go vet + gofmt -s チェック
make shell         # 開発コンテナに入る

# 単一テストの実行
docker compose exec wire-dev go test -mod=readonly -race -run TestXxx ./internal/wire

# フォーマット修正
docker compose exec wire-dev gofmt -s -w .
```

## CI が強制するチェック

- `gofmt -s`(簡略化フラグ付き)と `go vet`。違反すると CI が失敗する。
- 依存関係リストの一致(Linux で強制)。import を追加・変更したら必ず更新する:
  ```bash
  docker compose exec wire-dev sh -c './internal/listdeps.sh > ./internal/alldeps'
  ```
  一致確認: `docker compose exec wire-dev sh -c './internal/listdeps.sh | diff ./internal/alldeps -'`
- CI マトリックスは Go 1.26 / 1.27 × Linux / macOS / Windows。go.mod は `go 1.26.0` のため、Go 1.27 以降でしか使えない構文・標準ライブラリ API を使わない。
- ブランチ運用: develop ブランチは使わない。作業ごとに main からブランチを切り、main への PR で CI を通してマージする(CI の push 実行は main のみ)。
- ブランチ保護の必須チェックはマトリックス全体をまとめた `tests-ok` ジョブ。マトリックスのジョブ名を変えても必須チェックは影響を受けない。

## 非自明な注意点

- `_tutorial/` は `_` 始まりディレクトリのため `go build/test/vet ./...` の対象外だが、`gofmt -s` チェックの対象には含まれる。
- 生成コード(wire_gen.go)のビルドタグは `format.Source` 経由で新旧両形式(`//go:build` + `// +build`)が出力される。
- `internal/wire/integration_test.go` は `GOPROXY=off` で動作する(テストにネットワークは不要)。
- Go のツールは `.gitignore` を見ないため、`tmp/` に置いた Go のスクラッチが `./...` に巻き込まれる。`tmp/` に Go ファイルを置く前に `tmp/go.mod`(`module tmp` の 1 行。gitignore 済みなので clone 直後には無い)があることを確認し、無ければ作って別モジュールとして除外する。
- `.github/workflows/go-compat.yml` が週次 cron で Go の stable/oldstable に対する互換性チェックを実行し、失敗時は `internal/reportgocompat.sh` が `go-version-check` ラベルで重複防止しつつ Issue を自動起票する。public リポジトリの scheduled workflow は 60 日間リポジトリに活動がないと自動停止される点に注意。

## ドキュメント規約

英日ドキュメントは同期必須: `README.md` ↔ `JP_README.md`、`docs/*.md` ↔ `docs/jp/*.md`、`_tutorial/README.md` ↔ `_tutorial/JP_README.md`。英語版を変更したら対応する日本語版も必ず更新する。
