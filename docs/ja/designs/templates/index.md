# テンプレートの生成の設計

`cumin-trace init` が、プロダクトのリポジトリに何を、どう書くかを決める。書くものは、要件文書とソースコード全体構成のテンプレート、文書を書くための skill、図を描画するスクリプト、Pull Request の check の workflow、サイトを作り直す workflow の例、Pull Request でサイトを検査する workflow である。workflow がバイナリを入れる Action (`action.yml`) も、ここで扱う。

## 要件

- [テンプレートと skill](../../requirements/templates/index.md)
  - `CTR-TPL-001` テンプレートの生成
  - `CTR-TPL-002` 概要のテンプレート
  - `CTR-TPL-003` カテゴリごとの要件のテンプレート
  - `CTR-TPL-004` 技術要素のテンプレート
  - `CTR-TPL-007` 用語集のテンプレート
  - `CTR-TPL-008` 設計文書のテンプレート
  - `CTR-TPL-009` ソースコード全体構成のテンプレート
  - `CTR-TPL-005` 文書を書くための skill
  - `CTR-TPL-006` 図の描画
- [書式検査](../../requirements/check/index.md)
  - `CTR-CHK-005` Pull Request の check
- [コマンド](../../requirements/command/index.md)
  - `CTR-CMD-004` GitHub Actions でのコマンドの入手 ([リリースと workflow](release.md))
  - `CTR-CMD-002` バージョンの表示 ([コマンド](command.md))
  - `CTR-CMD-003` 引数の誤り ([コマンド](command.md))
- [ダッシュボード](../../requirements/dashboard/index.md)
  - `CTR-DASH-008` 自動での更新 ([リリースと workflow](release.md))
- [サイト](../../requirements/site/index.md)
  - `CTR-SITE-018` Pull Request でのサイトの検査 ([リリースと workflow](release.md))

## 全体像

[ソースコード全体構成](../../architecture/overview.md) の `cmd/cumin-trace`、`internal/scaffold`、最上位の `templates` にあたる。

![テンプレートの生成のパッケージ](templates-packages.svg)

図の元ファイル: [templates-packages.puml](templates-packages.puml)

![テンプレートの生成のシーケンス](templates-sequence.svg)

図の元ファイル: [templates-sequence.puml](templates-sequence.puml)

## 決めたこと

### コマンドは `cumin-trace init <prefix> [<area>]`

接頭辞を必須の引数で、最初のカテゴリを1つ、省略できる引数で受け取る。どちらも位置で決まる。現在のディレクトリに書く。

- 理由: 接頭辞はIDのすべてに現れるので、最初に決める。カテゴリは、`init` を実行するときにはまだ決まっていないことが多い。既定値で書くと、プロダクトはあとでIDと設定を書き換えることになる。
- 採らなかった案: 引数なしで、`PC` と `TASK` を書く。書式の例と同じ値になるが、どのプロダクトでも書き換えが要る。
- 採らなかった案: カテゴリも必須にする。カテゴリが決まる前に `init` を実行できない。
- 採らなかった案: `--prefix` と `--area` のフラグ。引数は2つだけで、順に意味が決まるので、フラグにする利点がない。
- 細部: [コマンド](command.md)

### 足りないファイルだけを書き、上書きしない

決まった順にファイルを1つずつ書く。すでにあるファイルは変えず、ファイルごとに `written <path>` か `skipped <path>: ...` を1行出す。ファイルは「なければ作る」の1回の操作で作る。

- 理由: `CTR-TPL-001` が上書きを禁じる。確かめてから書く2回の操作では、その間に作られたファイルを上書きしうる。
- 採らなかった案: すでにあるファイルが1つでもあれば、何も書かずに失敗する。あとから増えたテンプレート (skill など) を、すでに始めたリポジトリに足せない。
- 細部: [コマンド](command.md)

### 設定とカテゴリのページは、引数の値で書く

カテゴリがないときは、`.cumin-trace.toml` に `prefix` と `areas = []` を書き、カテゴリのページと図の例は書かない。最初のカテゴリのページは、カテゴリのテンプレートを持つ skill で書く。書式検査は、空の `areas` を受け付け、要件のない文書をエラーなしで通す ([設定ファイル](../check/settings.md))。

カテゴリがあるときは、`.cumin-trace.toml` に、その `prefix` と、その1つのカテゴリだけの `areas` を書く。カテゴリのページは `docs/ja/requirements/<カテゴリの小文字>/index.md` で、記入例のIDは `<prefix>-<area>-001` である。同じディレクトリに、図の例 `overview.puml` と、その描画の `overview.svg` を書く。`init` が用意するのは最初のカテゴリだけで、2つ目からのカテゴリは skill で書く。

- 理由: `init` が知るのはカテゴリの略号だけで、カテゴリの名前 (このリポジトリの `TPL` に対する `templates`) は知らない。略号から決まる名前は、その小文字だけである。ディレクトリ名は、Maintainer があとで変えてよい。書式検査は、カテゴリとディレクトリの名前が合っているかを確かめない ([設定ファイル](../check/settings.md))。生成した直後に、書式検査がエラーなしで通る (`CTR-TPL-001`)。
- 採らなかった案: ディレクトリ名をカテゴリの略号のまま大文字にする。ほかのディレクトリ (`docs/`、`requirements/`) が小文字なので、1つだけ大文字になる。
- 採らなかった案: カテゴリがないときに、`areas` を書かない。キーがないことと、カテゴリがまだないことの区別がつかない。
- 採らなかった案: カテゴリの名前を3つ目の引数で受け取る。最初の1つのカテゴリのためだけに、引数が増える。
- 細部: [ファイルと埋め込み](files.md)

### 書く文は、最上位の1つのパッケージに埋め込む

最上位のディレクトリ `templates/` を Go のパッケージ `templates` にし、`embed.FS` で持つ。埋め込むパスには、`.claude` の部分、`CLAUDE.md` という名前のファイル、`.github/workflows/` を入れない。書き出す先のパスは、`internal/scaffold/domain.go` の表で決める。

- 理由: それらのパスは、Agent が変えられない (保護されたパス、または `.github/workflows/`)。埋め込む側に置かなければ、Agent が文を直せる。
- 採らなかった案: 書き出す先と同じパスで埋め込む。Agent が skill と workflow を直せなくなる。
- 細部: [ファイルと埋め込み](files.md)

### 差し込む値は、決まった文字列の置き換えにする

`{{prefix}}`、`{{area}}`、`{{area_dir}}`、`{{areas}}`、`{{area_rows}}`、`{{version}}` の6つを、`strings.Replacer` で置き換える。`{{areas}}` と `{{area_rows}}` は、カテゴリがあるかどうかで値が変わるので、置き換えの前に Go のコードで値を作る。

- 理由: workflow は `${{ ... }}` を含むので、`text/template` の区切りと衝突する。値は6つだけで、カテゴリによる違いは Go で作る値に閉じるので、テンプレートには条件も繰り返しも要らない。
- 採らなかった案: `text/template`。workflow の `${{ ... }}` をすべて書き換えて逃がす必要がある。
- 細部: [ファイルと埋め込み](files.md)

### skill は `.claude/skills/cumin-trace-docs/` に、同じ埋め込みのファイルから書く

`SKILL.md` と `templates/` の10個のテンプレートを書く。8種類 (`CTR-TPL-001`) のテンプレートは、`docs/` に書くものと同じ埋め込みのファイルを、同じ値で置き換えて書く。設計文書の本体と細部のテンプレートは、skill にだけ書く。

- 理由: `CTR-TPL-005` は、skill のテンプレートの文が生成するものと同じであることを求める。同じファイルから書けば、ずれようがない。
- 採らなかった案: skill 用に別のファイルを持つ。文がずれても気付けない。
- 細部: [ファイルと埋め込み](files.md)

### 図のスクリプトは、cumin-works と同じ使い方にする

`scripts/render-diagrams.sh` と `tools/plantuml/Dockerfile` を書く。引数なし、`<in.puml> <out.svg>`、`--check <base>` の3つの使い方と、Docker のイメージ (`plantuml/plantuml:1.2025.4` に日本語のフォント) を cumin-works と同じにする。

- 理由: `CTR-TPL-006` が、cumin-works と同じ使い方を求める。同じイメージなら、どちらで描画しても同じ SVG になる。
- 採らなかった案: Docker を使わずに PlantUML の jar を動かす。Java のバージョンで SVG が変わりうる。
- 細部: [ファイルと埋め込み](files.md)

### workflow は、固定したバージョンの Action でバイナリを入れる

`init` が書く3つの workflow (check、サイト、サイトの検査) は、`uses: cloveclovedev/cumin-trace@<バージョン>` の1行でバイナリを入れる (`CTR-CMD-004`)。Action は、このリポジトリのルートの `action.yml` で、ランナーに合うバイナリと `checksums.txt` をリリースから取り、チェックサムを確かめてから `PATH` に置く。Go は要らない。バージョンは、`init` を実行したバイナリのバージョンである。バージョンを持たないバイナリは、workflow を書かずに `skipped` を出す。

- 理由: バージョンが `uses:` の1行にまとまるので、人も更新の bot も、1行を変えるだけでバージョンを上げられる。上げる Pull Request では、サイトの検査の workflow (`CTR-SITE-018`) が新しいテンプレートでサイトをビルドするので、壊れればマージの前に分かる。バージョンを固定すると、cumin-trace の新しいリリースで結果が黙って変わらない。
- バージョンは `action.yml` に書く。Action をコミットの SHA で固定すると、参照名からはバージョンが分からないためである。`release.yml` が、`action.yml` と違う tag を止める。
- 採らなかった案: workflow ごとにダウンロードの step を書く (v0.1.2 までの形)。バージョンが workflow ごとの `VERSION` の行にあり、更新の bot が上げられない。
- 採らなかった案: Action の参照名 (`github.action_ref`) からバージョンを決める。SHA で固定すると、リリースを指さない。
- 採らなかった案: workflow で `go install ...@<version>`。実行のたびにソースを取ってビルドする。
- 採らなかった案: バージョンのないバイナリは `latest` を書く。新しいリリースで結果が変わり、バージョンを固定する意味がなくなる。
- 細部: [リリースと workflow](release.md)

### このリポジトリは、バージョンのタグでリリースのバイナリを公開する

`v<数>.<数>.<数>` の形のタグ (プレリリースを除く) を push すると、workflow がテストし、4つの OS と CPU の組のバイナリをビルドし、`checksums.txt` を添えて GitHub のリリースにする。バイナリは、`-ldflags "-X main.version=<タグ>"` で自分のバージョンを知る。この workflow は Agent が書けない場所に置くので、Maintainer が [リリースと workflow](release.md) の全文を保守する。

- 理由: check の workflow が Go なしで動くには、ビルド済みのバイナリが要る。
- 採らなかった案: Go 1.24 からの、VCS のタグによるバージョンの自動の記録だけに頼る。checkout の取り方で、タグが見えないことがある。`go install ...@<version>` で入れたバイナリのためにだけ、それも読む。
- 細部: [リリースと workflow](release.md)
