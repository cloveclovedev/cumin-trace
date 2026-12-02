# ソースコード全体構成

cumin-trace のコードの地図である。機能ごとの設計文書は、この図のどこかにあたる。

![cumin-trace のパッケージ](overview.svg)

図の元ファイル: [overview.puml](overview.puml)

設計だけがあり、まだコードがないパッケージは、役割の終わりに「(未実装)」と書く。

| パッケージ | 役割 | 設計 |
|---|---|---|
| `cmd/cumin-trace` | 引数からコマンドを選び、結果を終了コードにする | なし |
| `internal/check` | 書式検査 | [書式検査](../designs/check/index.md) |
| `internal/requirement` | 要件文書を読み、要件のモデルにする。書式検査、出力、対応づけが共有する | [書式検査](../designs/check/index.md) |
| `internal/core` | `.cumin-trace.toml` を読む。サイトの `[site]` の表を受け付ける | [書式検査](../designs/check/index.md)、[構造化データの出力](../designs/export/index.md)、[要件と要求Issueの対応づけ](../designs/trace/index.md)、[サイト](../designs/site/index.md) |
| `internal/export` | `cumin-trace export`。すべての要件を JSON に出す。要件の JSON の形を持つ | [構造化データの出力](../designs/export/index.md) |
| `internal/trace` | `cumin-trace trace`。要件と要求Issueを対応づけ、進捗と不整合を JSON に出す。Issueのモデルを持ち、`internal/platform` の型から変える | [要件と要求Issueの対応づけ](../designs/trace/index.md) |
| `internal/platform` | GitHub の GraphQL API を読み、自分で定義した Go の型で返す。GraphQL の型はここで止める (要求Issueの一覧、sub-issue、閉じた Pull Request を実装) | [要件と要求Issueの対応づけ](../designs/trace/index.md) |
| `internal/scaffold` | `cumin-trace init`。テンプレート、skill、スクリプト、workflow をリポジトリに書く | [テンプレートの生成](../designs/templates/index.md) |
| `internal/site` | `cumin-trace site`。サイトのテンプレートを `.cumin-trace/site/` に書き出す | [サイト](../designs/site/index.md) |
| `templates` | リポジトリに書く文を埋め込む。リポジトリの最上位のディレクトリ | [テンプレートの生成](../designs/templates/index.md) |
| `action.yml` | バイナリを入れる GitHub Action。リポジトリの最上位のファイルで、`init` が書く workflow が `uses:` で使う。Go のパッケージではない | [テンプレートの生成](../designs/templates/index.md) の「リリースと workflow」 |
| `templates/site` | サイトのテンプレートを埋め込む。`cumin-trace site` が書き出す | [サイト](../designs/site/index.md)、[ダッシュボード](../designs/dashboard/index.md) |
| `.cumin-trace/site` (プロダクトのリポジトリ) | Astro + Starlight のサイト。文書と図だけから文書のページを作る。ダッシュボードのページは `.cumin-trace/trace.json` (`cumin-trace trace` の出力) を読む。Go のパッケージではない | [サイト](../designs/site/index.md)、[ダッシュボード](../designs/dashboard/index.md) |
