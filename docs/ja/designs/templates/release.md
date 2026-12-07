# リリースと workflow

[テンプレートの生成の設計](index.md) の細部。このリポジトリのリリースと、バイナリを入れる Action と、`init` が書く workflow を扱う。

## このリポジトリのリリース

`.github/workflows/release.yml` の全文は次のとおりである。Agent は `.github/workflows/` を書けないので、Maintainer がこのファイルを書き換える。

```yaml
name: release

# Runs on a version tag, for example v0.1.0. The tag is the version that the
# binaries print, that the action installs, and that cumin-trace init writes
# into the workflows.
# A pre-release tag (v0.1.0-rc.1) does not match: init treats it as no version.
on:
  push:
    tags:
      - 'v[0-9]+.[0-9]+.[0-9]+'

permissions:
  contents: write

jobs:
  release:
    name: release
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      # The publish step authenticates with GH_TOKEN. Keep the write token out
      # of .git/config while the tests and their dependencies run.
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      # The action installs the version that action.yml names. A tag that
      # differs would publish an action that installs another release.
      - name: Check the version of the action
        env:
          VERSION: ${{ github.ref_name }}
        run: |
          if ! grep -qxF "        VERSION: $VERSION" action.yml; then
            echo "::error file=action.yml::action.yml installs another version than $VERSION. Change it before the tag."
            exit 1
          fi
      - uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0
        with:
          go-version-file: go.mod
      - name: go vet
        run: go vet ./...
      - name: go test
        run: go test -race ./...
      - name: Build the binaries
        env:
          VERSION: ${{ github.ref_name }}
        run: |
          mkdir dist
          for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
            os="${target%/*}"
            arch="${target#*/}"
            CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath \
              -ldflags "-X main.version=$VERSION" \
              -o "dist/cumin-trace-$os-$arch" ./cmd/cumin-trace
          done
          cd dist
          sha256sum cumin-trace-* > checksums.txt
      - name: Publish the release
        env:
          GH_TOKEN: ${{ github.token }}
          VERSION: ${{ github.ref_name }}
        run: gh release create "$VERSION" --verify-tag --title "$VERSION" --generate-notes dist/*
```

リリースのファイル:

| ファイル | 中身 |
|---|---|
| `cumin-trace-linux-amd64`、`cumin-trace-linux-arm64`、`cumin-trace-darwin-amd64`、`cumin-trace-darwin-arm64` | Action はランナーに合うものを入れる。手元で `init` と `check` を実行する人も使う |
| `checksums.txt` | 4つのバイナリの SHA-256。`sha256sum` の出力の形 (`<hash>  <file>`) |

- tag と `action.yml` のバージョンが違えば、テストの前に止める。tag の Action が別のリリースのバイナリを入れることを防ぐ。`action.yml` のバージョンを書き換える Pull Request を、tag の前にマージする (下の「リリースの手順」)。
- checkout は `persist-credentials: false` にする。job は `contents: write` を持つので、既定の `true` では、書き込みのできるトークンが `.git/config` に残ったまま、テストと依存先のコードが動く。公開の step は `GH_TOKEN` で `gh` を認証するので、git の認証情報は要らない。
- テストは `ci.yml` と同じ `go vet ./...` と `go test -race ./...` にする。CI を通っていないコミットにタグを打っても、同じ検査を通ったものだけを公開する。
- `concurrency` は書かない。タグごとに別のリリースを作るので、並んで動いてもぶつからない。同じ group で待てる run は1つだけで、待っている run は次の run に取り消される。タグをまとめて push すると、間のリリースが黙って作られない。

## リリースの手順

1. `action.yml` の `VERSION` を新しいバージョンにする Pull Request をマージする。
2. そのコミットに tag (`vX.Y.Z`) を打って push する。
3. `release.yml` が、バージョンを確かめ、テストを通し、バイナリを載せる。
4. 破壊的変更を含むときは、生成されたノートの先頭に、何が壊れるかと直し方を足す。破壊的変更の Pull Request は、タイトルに `!` を付け (`feat(site)!: ...`)、説明に「Release notes」の節を書く。ノートの文は、その節から取る。`gh release edit vX.Y.Z --notes-file <file>` はノートの全体を置き換えるので、ファイルには、足す文のあとに今のノート (`gh release view vX.Y.Z --json body --jq .body`) を続ける。

1 を忘れると、3 が最初の step で止まり、リリースはできない。`action.yml` を直してから tag を打ち直す。

1 から 3 が終わるまで、`main` の Action と新しい tag の Action は、まだないリリースを取りに行って失敗する (404)。tag や SHA が「同じバイナリを入れる」のは、リリースを公開した tag のコミットだけである。3 がリリースを公開する前に失敗したら、更新の bot がその tag を提案する前に、tag を消す。そのバージョンのドラフトのリリースが残っていれば、それも消す (`gh release list` に `Draft` と出る)。直してから、同じバージョンで 1 から打ち直す。

4 は、`--generate-notes` が Pull Request のタイトルを並べるだけで、プロダクトで何が失敗し、どう直すかを書かないためである。ノートはリポジトリに持たないので、公開のあとに Maintainer が足す。ノートは Immutable releases でも書き換えられる (下の「確かめたこと」)。公開から 4 までの間は、ノートに破壊的変更の説明がない。この間に更新の bot が Pull Request を作ると、その説明にも載らない。4 は公開のすぐあとに行う。

このリポジトリは Immutable releases を有効にしている。公開したリリースの tag は動かせず、消せない。添付したファイルも変えられない。リリースを消しても、同じ tag 名はもう使えない。公開したあとで tag かファイルに問題を見つけたら、直して次のパッチバージョンを出す。リリースのタイトルとノートは、公開のあとも `gh release edit` で直せる。

- 理由: Action の利用者は tag で Action を参照する。公開した tag が別のコミットを指すと、利用者の workflow が、利用者の変更なしに別のコードを動かす。Immutable releases なら、管理者でも tag を付け替えられない。このリポジトリの tag のルールセット (`cumin-tags`) も tag の作成、更新、削除を止めるが、bypass の一覧に管理者のロールがあるので、管理者は付け替えられる。
- `gh release create` は、ファイルを付けるとき、ドラフトで作ってファイルを載せ終えてから公開する。公開のあとにファイルを足さないので、Immutable releases でも動く (下の「確かめたこと」の `gh` のソース)。v0.1.5 のリリースで、Immutable releases を有効にしたあとも `release.yml` が通ることを確かめた。載せるのに失敗したとき、`gh` はドラフトを消す。job が途中で止まると (`timeout-minutes` や手での取り消し)、ドラフトは残る。
- Immutable releases を有効にする前のリリース (v0.1.4 まで) は、Immutable にならない (2026-12-06 に `gh release view v0.1.4 --json isImmutable` が `false` を返した)。これらの tag は、tag のルールセットだけが守る。v0.1.5 からは Immutable である (2026-12-07 に `gh release view v0.1.5 --json isImmutable` が `true` を返した)。利用者を v0.1.5 以降に上げれば守りが揃う。

## Action

リポジトリのルートの `action.yml` である (`CTR-CMD-004`)。プロダクトの workflow は `uses: cloveclovedev/cumin-trace@<参照>` で使う。

```yaml
name: cumin-trace
description: Installs the cumin-trace binary of the version of this action, checks its checksum, and puts it on the PATH.
author: cloveclovedev

# The version of the binary is written below, not taken from the reference of
# the action. A workflow may pin the action to a commit SHA, and a SHA names
# no release. release.yml stops a release whose tag differs from it, so the
# action of a tag installs the binary of the same tag (CTR-CMD-004).
runs:
  using: composite
  steps:
    - name: Install cumin-trace
      shell: bash
      env:
        VERSION: v0.1.5
      run: |
        case "$RUNNER_OS/$RUNNER_ARCH" in
          Linux/X64) file=cumin-trace-linux-amd64 ;;
          Linux/ARM64) file=cumin-trace-linux-arm64 ;;
          macOS/X64) file=cumin-trace-darwin-amd64 ;;
          macOS/ARM64) file=cumin-trace-darwin-arm64 ;;
          *) echo "::error::cumin-trace has no binary for $RUNNER_OS/$RUNNER_ARCH"; exit 1 ;;
        esac
        dir="$RUNNER_TEMP/cumin-trace"
        mkdir -p "$dir/bin"
        cd "$dir"
        # The releases of this public repository need no token.
        url="https://github.com/cloveclovedev/cumin-trace/releases/download/$VERSION"
        curl --fail --silent --show-error --location --retry 3 --remote-name "$url/$file"
        curl --fail --silent --show-error --location --retry 3 --remote-name "$url/checksums.txt"
        # checksums.txt lists four binaries. Only the line of this one is
        # checked; without the line, grep fails, and so does the step.
        if command -v sha256sum > /dev/null; then
          grep " $file\$" checksums.txt | sha256sum --check -
        else
          grep " $file\$" checksums.txt | shasum -a 256 --check -
        fi
        mv "$file" bin/cumin-trace
        chmod +x bin/cumin-trace
        echo "$dir/bin" >> "$GITHUB_PATH"
        bin/cumin-trace version
```

- バージョンは `action.yml` に書き、Action の参照名からは決めない。workflow は Action をコミットの SHA で固定することがあり (このリポジトリのテンプレートも、ほかの Action をそうしている)、そのとき参照名は SHA で、リリースを指さない。tag で参照しても SHA で参照しても、その時点の `action.yml` を読むので、同じバイナリが入る。
- Action のバージョンは、バイナリのバージョンと同じである。`release.yml` が、違う tag を止める。
- リリースのファイルは、公開リポジトリから `curl` で取る。token は要らないので、ほかのアカウントの非公開リポジトリからも使える。`gh` も使わない。
- ランナーの OS とアーキテクチャ (`RUNNER_OS`、`RUNNER_ARCH`) から、4つのバイナリのどれを取るかを決める。ほかの組み合わせ (Windows など) は、エラーで止める。
- チェックサムは、`sha256sum` があればそれで、なければ `shasum -a 256` で確かめる。どちらも、取ったバイナリの行だけを `--check -` に渡す。行がなければ `grep` が失敗し、step が失敗する。composite の `run` には `shell` が要るので、`shell: bash` (`bash --noprofile --norc -eo pipefail {0}`) にする。パイプの中の失敗も step の失敗になる。
- バイナリを `$RUNNER_TEMP/cumin-trace/bin/cumin-trace` に置き、そのディレクトリを `GITHUB_PATH` に足す。続く step は `cumin-trace` の名前で実行できる。最後に `cumin-trace version` で、入れたバージョンを出す。

## プロダクトの check の workflow

`init` が書く `.github/workflows/cumin-trace-check.yml` である。埋め込みは `templates/workflows/cumin-trace-check.yml` で、文は下と同じである。`{{version}}` は、`init` を実行したバイナリのバージョンになる。

```yaml
name: cumin-trace check

# No path filter on pull_request. A workflow that is skipped leaves a required
# check pending, and the pending check blocks the merge.
on:
  pull_request:

permissions:
  contents: read

jobs:
  cumin-trace-check:
    name: cumin-trace check
    runs-on: ubuntu-latest
    timeout-minutes: 5
    steps:
      # The steps need no git credentials. Keep the token out of .git/config.
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      # Installs the binary of the version of the action and puts it on the PATH.
      - uses: cloveclovedev/cumin-trace@{{version}}
      - name: cumin-trace check
        run: cumin-trace check
```

- checkout は `persist-credentials: false` にする。どの step も git の認証情報を使わない。
- バイナリは Action で入れる (上の「Action」)。Go は要らない。
- バージョンを上げるときは、`uses:` の行の参照を書き換える。この1行を変えると、check、サイトのテンプレート、サイトの検査が、そろって新しいバージョンになる。SHA で固定するときは、`uses: cloveclovedev/cumin-trace@<SHA> # vX.Y.Z` のように、バージョンを注釈に書く。

## プロダクトのサイトの workflow

`init` が書く `.github/workflows/cumin-trace-site.yml` である (`CTR-DASH-008`)。埋め込みは `templates/workflows/cumin-trace-site.yml` で、文は下と同じである。`{{version}}` は、check の workflow と同じく、`init` を実行したバイナリのバージョンになる。ページの側の設計は [ダッシュボードのページ](../dashboard/page.md) の「workflow の例」にある。

```yaml
name: cumin-trace site

# Rebuilds the site with the progress of the requirements on every push to
# main and once a day. The workflow does not publish the site. Add a last
# step that puts .cumin-trace/site/dist/ where the site is published. The
# publish step also needs its own write permissions.
#
# GitHub can delay or drop a scheduled run when the load is high, mostly at
# the start of an hour. The minute 42 avoids the start of the hour.
# 19:42 UTC is 4:42 in Japan time: the site is fresh before the day starts.
on:
  push:
    branches:
      - main
  schedule:
    - cron: '42 19 * * *'

permissions:
  contents: read
  issues: read
  pull-requests: read

jobs:
  cumin-trace-site:
    name: cumin-trace site
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      # The steps need no git credentials. Keep the token out of .git/config.
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
          # The trace reads the git history of the documents. Fetch all of it.
          fetch-depth: 0
      # Installs the binary of the version of the action and puts it on the PATH.
      - uses: cloveclovedev/cumin-trace@{{version}}
      - name: cumin-trace site
        run: cumin-trace site
      # A failed trace fails the job, and the later steps do not run. The
      # site is not built, and the published site stays as it was.
      - name: cumin-trace trace
        env:
          GITHUB_TOKEN: ${{ github.token }}
        run: cumin-trace trace > .cumin-trace/trace.json
      - uses: actions/setup-node@949feb2413d6458794dcd2491c4babbbce0c15c1 # v7.1.0
        with:
          node-version-file: .cumin-trace/site/.node-version
          cache: npm
          cache-dependency-path: .cumin-trace/site/package-lock.json
      - name: npm ci
        run: npm --prefix .cumin-trace/site ci
      - name: Build the site
        run: npm --prefix .cumin-trace/site run build
```

- きっかけは、`main` への `push` と、毎日 19:42 (UTC) の `schedule` である。19:42 (UTC) は日本時間の 4:42 であり、1日が始まる前にサイトが新しくなる。文書の変更と、GitHub の Issue の変化の両方を、ふつうは1日以内にサイトに出す。GitHub は、負荷が高いときに schedule の実行を遅らせるか落とすことがあり、毎時0分に多い。そのため0分を避ける。公開リポジトリで60日間活動がないと、GitHub は schedule を止める。
- 権限は `contents: read`、`issues: read`、`pull-requests: read` だけである。`trace` に渡す token は、Issue と pull request を読むだけで足りる (`CTR-TRC-007`)。
- checkout は `persist-credentials: false` にする。どの step も git の認証情報を使わない。
- checkout は `fetch-depth: 0` で、すべての履歴を取る。`trace` は、変更後の未起票 (`CTR-TRC-010`) を git の履歴で決め、履歴が足りないとエラーで終わる。既定の `1` では、1つの commit だけを取る。
- cumin-trace は、check の workflow と同じ Action で入れる。
- `trace` の step には `shell` を書かない。GitHub は `bash -e {0}` を実行するので、`trace` が 0 以外の終了コードで終わると、step が失敗する。続く step は既定の `if: success()` で動かないので、サイトはビルドされない。公開している場所のサイトは前のまま残る。
- `GITHUB_REPOSITORY` は、GitHub Actions が設定する。`trace` は、そこから読むリポジトリを決める ([対応づけのコマンド](../trace/command.md))。
- 公開の step も、成果物のアップロードもない。`.cumin-trace/site/dist/` をどこに置くかは、プロダクトが最後に step を足して決める。書いていない権限は `none` になるので、公開の step に要る書き込みの権限も、プロダクトが足す。
- `setup-node` は、`.github/workflows/site.yml` と同じく npm のキャッシュを使う。
- `actions/checkout` と `actions/setup-node` のコミットは、このリポジトリの `.github/workflows/site.yml` と同じである。

## プロダクトのサイトの検査の workflow

`init` が書く `.github/workflows/cumin-trace-site-check.yml` である (`CTR-SITE-018`)。埋め込みは `templates/workflows/cumin-trace-site-check.yml` で、文は下と同じである。`{{version}}` は、ほかの workflow と同じく、`init` を実行したバイナリのバージョンになる。

```yaml
name: cumin-trace site check

# Builds the site on every pull request and checks its pages, for example for
# broken links. A pull request that raises the version of cumin-trace shows
# here whether site/custom.css and site/config.mjs still fit the new site
# template. The site has no progress of the requirements: the workflow does
# not run the trace.
#
# No path filter on pull_request. A workflow that is skipped leaves a required
# check pending, and the pending check blocks the merge.
on:
  pull_request:

permissions:
  contents: read

jobs:
  cumin-trace-site-check:
    name: cumin-trace site check
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      # The steps need no git credentials. Keep the token out of .git/config.
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      # Installs the binary of the version of the action and puts it on the PATH.
      - uses: cloveclovedev/cumin-trace@{{version}}
      - name: cumin-trace site
        run: cumin-trace site
      - uses: actions/setup-node@949feb2413d6458794dcd2491c4babbbce0c15c1 # v7.1.0
        with:
          node-version-file: .cumin-trace/site/.node-version
          cache: npm
          cache-dependency-path: .cumin-trace/site/package-lock.json
      - name: npm ci
        run: npm --prefix .cumin-trace/site ci
      # check-site builds the site, then checks the pages.
      - name: Build and check the site
        run: npm --prefix .cumin-trace/site run check-site
```

- きっかけは、すべての Pull Request である。cumin-trace のバージョンを上げる Pull Request では、`site/custom.css` と `site/config.mjs` が新しいテンプレートに合うかが、マージの前に分かる。
- `check-site` は、サイトをビルドしてから、ページを検査する ([サイトの設計](../site/index.md))。リンク切れなどがあれば失敗する。
- `trace` は実行しない。進捗のないサイトをビルドする。権限は `contents: read` だけで、Issue を読まない。
- check の workflow と分けるのは、check に Node.js とサイトのビルドを待たせないためである。
- `actions/setup-node` のコミットと npm のキャッシュは、サイトの workflow と同じである。

## 確かめたこと

公式ページ (2026-10-14 に読んだ):

- <https://cli.github.com/manual/gh_release_create>: `gh release create [<tag>] [<filename>... | <pattern>...]`。`--verify-tag` は、リモートにタグがなければ止める。`--generate-notes` は、タイトルとノートを自動で作る。
- <https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/immutable-releases> (2026-12-06 に読んだ): 「Immutable releases are releases where the assets and associated Git tag cannot be changed after publication.」tag は動かせず、リリースがある間は消せない。リリースを消せば tag も消せるが、同じ tag 名は使えない。
- <https://github.com/cli/cli/blob/v2.106.1/pkg/cmd/release/create/create.go> (v2.106.1、2026-12-06 に読んだ。v0.1.5 を公開したランナーの `gh` は 2.106.0 で、このファイルは v2.106.1 と同じである。ランナーのイメージ `ubuntu26/20261129.15` の Readme で 2026-12-07 に確かめた): ファイルを付けてドラフトでないリリースを作るとき、`draftWhileUploading` でドラフトとして作り、ファイルを載せ終えてから公開する。載せるのに失敗したら、ドラフトを消す。
- <https://docs.github.com/en/actions/writing-workflows/choosing-what-your-workflow-does/using-github-cli-in-workflows>: GitHub CLI は GitHub のランナーに最初から入っている。step ごとに `GH_TOKEN` を設定する。
- <https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax> (2026-12-02 に読んだ): メタデータのファイル名は `action.yml` か `action.yaml`。composite の `runs.steps[*].shell` は「Required if `run` is set.」、`runs.steps[*].env` はその step だけの環境変数である。「Using the commit SHA of a released action version is the safest for stability and security.」
- <https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands> (2026-12-02 に読んだ): `GITHUB_PATH` に足したディレクトリは、ジョブの後続の step で使え、足した step の中では使えない。
- <https://docs.github.com/en/actions/reference/workflows-and-actions/variables> (2026-12-02 に読んだ): `RUNNER_OS` は `Linux`、`Windows`、`macOS`、`RUNNER_ARCH` は `X86`、`X64`、`ARM`、`ARM64`。`RUNNER_TEMP` はランナーの一時ディレクトリで、ジョブの始めと終わりに空になる。
- <https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions> (2026-12-02 に読んだ): ほかのリポジトリの Action は `{owner}/{repo}@{ref}` で参照し、「The action must be stored in a public repository.」Marketplace への公開は要らない。
- <https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository> (2026-12-02 に読んだ): リポジトリや Organization の設定で、使える Action を絞れる。絞ったプロダクトでは、`cloveclovedev/cumin-trace@*` を許す必要がある。
- <https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax>: `on.push.tags` は `refs/tags` に対するパターンである。フィルタのパターンで、`+` は直前の文字の1回以上、`[]` は括弧の中の1文字に合う (例 `v[12].[0-9]+.[0-9]+`)。`shell` を書かないと `bash -e {0}`、`shell: bash` では `bash --noprofile --norc -eo pipefail {0}` を実行する。「By default, fail-fast behavior is enforced using `set -e` for both `sh` and `bash`.」`continue-on-error` は「Prevents a job from failing when a step fails」で、サイトの workflow には書かない。`contents: write` で、リリースを作れる。権限を1つでも書くと、書かない権限は `none` になる。
- <https://docs.github.com/en/actions/reference/workflows-and-actions/expressions> (2026-10-20 に読んだ): `success()` は「Returns `true` when all previous steps have succeeded」。「A default status check of `success()` is applied unless you include one of these functions.」このため、失敗した step のあとの step は動かない。
- <https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows> (2026-10-20 に読んだ): `schedule` は「can be delayed during periods of high loads」、「High load times include the start of every hour」、「some queued jobs may be dropped」。「In a public repository, scheduled workflows are automatically disabled when no repository activity has occurred in 60 days.」
- <https://github.com/actions/checkout/blob/main/README.md> (2026-10-22 に読んだ): `fetch-depth` は「Number of commits to fetch. 0 indicates all history for all branches and tags.」で、既定は `1` である。
- <https://docs.github.com/en/actions/reference/workflows-and-actions/contexts>: `github.ref_name` は、実行のきっかけのブランチかタグの短い名前である。
- `actions/checkout` と `actions/setup-go` のコミットは、このリポジトリの `.github/workflows/ci.yml` と同じである。

手元の実行 (2026-12-02、macOS arm64): `action.yml` の `run` の文を、`VERSION=v0.1.2`、`RUNNER_OS=macOS`、`RUNNER_ARCH=ARM64` で動かした。`curl` で取った `cumin-trace-darwin-arm64` が `OK` になり、`GITHUB_PATH` に `bin` のディレクトリが書かれ、`v0.1.2` が出た。`sha256sum` を使えなくしても、`shasum -a 256` で同じく通った。1バイト足したバイナリは、どちらでも `FAILED` で終了コード 1 になった。`checksums.txt` にない名前では、`grep` が終了コード 1 になった。`RUNNER_OS=Plan9` は `::error::` を出して止まった。

手元の実行 (Go 1.27.2、macOS): workflow の「Build the binaries」と同じ `for` の文で、4つのバイナリをビルドできた。`sha256sum` で `checksums.txt` を作り、`grep ' cumin-trace-linux-amd64$' checksums.txt | sha256sum --check -` が `cumin-trace-linux-amd64: OK` を出した。

GitHub のランナーの上の実行 (2026-12-06): v0.1.3 の Action を使うプロダクトの Pull Request で、check とサイトの検査の workflow が通った。公開リポジトリ (cumin-works、press-start) と、同じ組織の非公開リポジトリで通った。v0.1.4 の Action は、ほかのアカウントの非公開リポジトリでも、check、サイトの検査、`main` のサイトの workflow で通った。Action は、特定の tag のファイルを取る URL (`releases/download/v0.1.3/<file>`) からバイナリと `checksums.txt` を取れた。公式のページは `releases/latest/download/` の形だけを書いている。

GitHub のランナーの上の実行 (2026-12-07): Immutable releases を有効にしたあとの最初のリリース v0.1.5 で、`release.yml` が通った。リリースはドラフトでなく、Immutable で、4つのバイナリと `checksums.txt` が付いた。公開のあとも、`gh release edit v0.1.5 --notes-file <file>` でノートを書き換えられた。

