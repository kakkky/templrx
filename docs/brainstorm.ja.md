# templrx ブレストメモ

2026-12-04 時点。要求と方向性のレベルで、設計の詳細は未確定。

## 目次

1. [ゴール](#1-ゴール)
2. [課題](#2-課題)
3. [思想](#3-思想)
4. [書き心地 (暫定)](#4-書き心地-暫定)
   1. [コンポーネント](#41-コンポーネント)
   2. [ページとハンドラ](#42-ページとハンドラ)
   3. [TS を書く (External)](#43-ts-を書く-external)
5. [仕組み (暫定)](#5-仕組み-暫定)
   1. [全体像](#51-全体像)
   2. [動きの流れ](#52-動きの流れ)
   3. [templrx の部品](#53-templrx-の部品)
      1. [templrx generate (コンパイラ)](#531-templrx-generate-コンパイラ)
      2. [ブラウザのランタイム](#532-ブラウザのランタイム)
      3. [templ 用の API](#533-templ-用の-api)
      4. [CLI](#534-cli)
6. [未決の論点](#6-未決の論点)
7. [退けた案](#7-退けた案)
8. [参考・競合](#8-参考競合)
9. [命名](#9-命名)

## 1. ゴール

- Go の新しいフロントエンドフレームワーク。「Go で Web をやるならこれ」を目指す
- どのプロジェクトにもあと載せできる
- SSR 前提。hotwire は思想として取り入れ、内部で使う。利用者には見せない
- コンポーネント至高。JSON でのやり取りは不要
- 技術的に難しくても、理想の形を目指す

きっかけは Next.js の [route-go](https://nextjs.org/docs/app/api-reference/file-conventions/route-go)。Next.js に Go が入るなら、逆に Go に front を取り込む。

## 2. 課題

kakkky.dev (templ + hotwire-go) での実感。

- 1 つの UI 部品の知識が templ・handler・Stimulus controller・registry・layout に分散し、約束事が文字列で型が通らない
- JS に型がない
- クライアント側の状態管理が書きづらい (DOM を手で同期している)

## 3. 思想

- UI は presentation。コンポーネントは DB やサーバを知らない (Server Components / Server Actions は採らない)
- サーバとのやり取りは、普通の Go のハンドラと HTML の form / link。応答は HTML
- 体験としては「front で動く Go」
- hotwire (HTML over the wire) の考え方を土台にする。ただし利用者は hotwire を意識しない。frame / stream / Stimulus といった Turbo の概念は templrx の中に隠す

## 4. 書き心地 (暫定)

### 4.1 コンポーネント

- コンポーネントは普通の templ 関数。templrx の機能 (`templrx.State`、`templrx.OnClick` など) を使うと、ブラウザで動くコンポーネントになる。使わなければ、これまでどおりサーバで描画されるだけ
- 種類は 1 つだけ。使う側は区別しない (`@TagFilter(tags)` も `@Footer()` も同じ呼び方)
- props は関数の引数
- 状態は `{{ x := templrx.State(初期値) }}` で宣言し、変更は普通の代入で行う。代入すると画面が更新される
  - `{{ }}` は templ が元々持っている、Go の文を書く構文 (https://templ.guide/syntax-and-usage/raw-go)
  - 戻り値は元の型そのもの (`templrx.State[T]` は `type State[T any] = T` の型エイリアス、Go 1.24 以上)。代入も `append` も普通に書ける
  - Svelte 5 の `let x = $state(0)` と同じ考え方。React のように setter を呼ぶ方式は採らない
  - 遷移をまたいで残す状態は `templrx.Persist(初期値)`
  - `templrx.State` を `if` や `for` の中で呼ぶとコンパイルエラーにする。呼び出しの場所が静的に決まるので、React の hooks のような「呼び出しの順番を変えてはいけない」規則は要らない
- ロジックはクロージャか普通の Go の関数に書く。値を受け取って返す関数にすると、テストもしやすい
- イベントは `{ templrx.OnClick(func() { ... })... }` で結び付ける (templ の属性の展開)
  - Web 標準のイベントごとに関数を用意する (`templrx.OnClick`、`templrx.OnInput`、`templrx.OnSubmit`、`templrx.OnKeyDown` など)
  - ハンドラはイベントの型付きの値を受け取れる (`templrx.OnInput(func(e dom.InputEvent) { q = e.Value() })`)
  - イベントは数十種類あるので、関数は WebIDL (イベント名とイベントの型の対応が書かれている) から生成し、手で保守しない
  - `e.PreventDefault()` などは Go のハンドラの中で呼ぶ。debounce などは goroutine と `time` で書ける

```templ
// tag_filter.templ
templ TagFilter(tags []Tag) {
	{{ selected := templrx.State([]string{}) }}
	<form action="/articles" method="get">
		for _, t := range tags {
			<button
				type="button"
				aria-pressed={ strconv.FormatBool(slices.Contains(selected, t.Slug)) }
				{ templrx.OnClick(func() { selected = toggle(selected, t.Slug) })... }
			>
				{ t.Name }
			</button>
		}
		for _, s := range selected {
			<input type="hidden" name="tag" value={ s }/>
		}
		<button>絞り込む</button>
	</form>
}

func toggle(selected []string, slug string) []string {
	if i := slices.Index(selected, slug); i >= 0 {
		return slices.Delete(selected, i, i+1)
	}
	return append(selected, slug)
}
```

### 4.2 ページとハンドラ

- ページも普通の templ。templrx を使うコンポーネントも、使わないコンポーネントも同じように並べる
- ハンドラは一切変えない。`templ.Handler(...)` や `component.Render(ctx, w)` のままでよい
- レイアウトに `@templrx.Head(...)` を 1 行足す。templrx の JS (Turbo を含む) の読み込みと、Turbo の設定 (morph など) の meta を出す

```templ
// layout.templ
templ Layout() {
	<html>
		<head>
			<link rel="stylesheet" href="/static/styles.css"/>
			@templrx.Head("/static/templrx.gen.js")
		</head>
		<body>{ children... }</body>
	</html>
}
```

```templ
// articles_page.templ
templ ArticlesPage(articles []Article, tags []Tag) {
	@Layout() {
		<h1>記事一覧</h1>
		@TagFilter(tags)
		@ArticleList(articles)
		@Footer()
	}
}
```

```go
// handler.go (templrx を入れる前と同じ)
func (h *Handler) Articles(w http.ResponseWriter, r *http.Request) {
	tags, _ := h.repo.ListTags(r.Context())
	articles, _ := h.repo.FindByTags(r.Context(), r.URL.Query()["tag"])
	ArticlesPage(articles, tags).Render(r.Context(), w)
}
```

### 4.3 TS を書く (External)

- TS で書く必要が出てきたら **External** にする。External は「実装が Go の外 (TS) にあるコンポーネント」
  - 名前は Kotlin / ReScript の `external` (実装が JS 側にある宣言) から。見た目を持つもの (エディタ) にも、振る舞いだけのもの (tooltip) にも当てはまる
  - 実装の言語は `src` の拡張子で決まる。最初は `.ts` / `.js` だけに対応し、`.wasm` などは必要になってから考える
- TS が必要になる場面
  - JS ライブラリを使う (CodeMirror、ECharts など。代表例)
  - templrx が Go から使えるようにしていないブラウザの API を使う
  - canvas など、DOM を細かく命令的に操作する
  - 既存の TS の資産を持ち込む
- 利用者が覚える概念は 2 つだけ
  - コンポーネント: templ で書く
  - External: 実装を TS で書く。子要素も受け取れる
  - (逃げ道) 型なしで JS を直接呼ぶ (`syscall/js` 風)

宣言 (templ):

```templ
templ MarkdownEditor(value string, onChange func(doc string)) {
	@templrx.External("./markdown_editor.ts")
}
```

- 普通の templ 関数として宣言し、本体で TS の実装を指す。Go が親で、TS の場所は Go 側で決める
- `templrx.External` を呼んでいる関数の引数が、そのまま props になる
  - props の名前は引数名。Go の引数は小文字で始まるので、TS としても自然な名前になる (`value`、`onChange`)
  - TS 側はオブジェクトとして名前で受け取るので、引数の順番は関係ない
  - 引数名を変えると、TS 側の古い名前は型エラーになる
- 本体には `@templrx.External(...)` だけを書く (それ以外はコンパイルエラー)
- templrx がやること
  - TS の型の生成: 関数のシグネチャから生成する (Go が正)。`string` → `string`、数値型 → `number`、`[]T` → `T[]`、struct → object、`func(T)` → `(v: T) => void`
  - 値の受け渡し: Go の値を props として TS に渡す。`func` は JS の関数として渡し、呼ばれたら引数を Go の値に戻して実行する
  - 寿命の管理: mount (本体)、`onUpdate`、`onUnmount` を呼ぶ
- 使える型は Go と TS の両方で表現できるものだけ
  - 使える: `string`、数値型、`bool`、slice、文字列キーの map、struct、`func`
  - 使えない: channel。`interface{}` / `any` は保留
  - 個別に規則が要る: `time.Time`、ポインタなど

使う側 (templ):

```templ
templ PostForm(initial string) {
	{{ body := templrx.State(initial) }}
	<form method="post">
		@MarkdownEditor(body, func(doc string) { body = doc })
		<input type="hidden" name="body" value={ body }/>
		<button>保存</button>
	</form>
}
```

- 普通のコンポーネントと同じ呼び方。中身が TS かどうかを、使う側は意識しない

中身 (TS):

```ts
import type { MarkdownEditor } from "templrx:types"

export default defineExternal<MarkdownEditor>((host, props, { onUnmount }) => {
	const view = new EditorView({
		doc: props.value,
		parent: host,
		extensions: [
			basicSetup,
			markdown(),
			EditorView.updateListener.of(u => {
				if (u.docChanged) props.onChange(u.state.doc.toString())
			}),
		],
	})
	onUnmount(() => view.destroy())
})
```

- `host` は templrx が External の位置に出力する箱 (`<templrx-external>`)。TS はこの中にライブラリを描画する
- ライフサイクル
  - 描画のライフサイクル (mount → update → unmount) の語彙に揃える
  - mount: 関数の本体。External が画面に現れたときに 1 回だけ実行される
  - update: `onUpdate(prev => ...)` で登録する。props が変わったときに呼ばれ、前回の値 `prev` を受け取る
  - unmount: `onUnmount(() => ...)` で登録する。画面から消えるときに呼ばれる (React の `useEffect` の cleanup と同じ)
  - 必要な段階だけ登録すればよい。`onUpdate` がなければ、props の変化はライブラリに反映されない (mount 時の値で作ったまま)
  - 登録する関数は、その場では実行されずランタイムに預けられる (`addEventListener` と同じ)
- `props` は常に最新の値を返す (中身は getter)。React のクラスコンポーネントの `this.props` や Lit と同じ
  - 親の再描画のたびに `func` の引数は作り直されるので、mount 時の値を掴み続ける罠 (stale closure) を避けるため
- いつ呼ぶかはランタイムが決め、何をするかは TS が書く。Go は描画を通じてきっかけを作るだけ
  - mount: 親のコンポーネントが External を初めて描画した
  - update: 親の状態が変わって再描画され、渡す引数が前回と変わった
  - unmount: 親がその External を描画しなくなった (`if` で消えた、ページ遷移など)
- イベントは Go のクロージャがそのまま JS の関数になるので、TS から直接呼べる。直列化 (JSON) は挟まない (WASM 方式にはない利点)
- ランタイムは External の箱を custom element にし、morph が箱の中に触れないようにする

子要素を受け取る External (Svelte の action に当たる用途):

Go が描画した要素に、JS ライブラリで振る舞いだけを付けたいとき (tooltip、並べ替え、アニメーションなど) に使う。templ の children の仕組みをそのまま使う。

宣言 (templ):

```templ
templ Tooltip(text string) {
	@templrx.External("./tooltip.ts") {
		{ children... }
	}
}
```

使う側 (templ):

```templ
@Tooltip("記事を共有する") {
	<button type="button">共有</button>
}
```

サーバが返す HTML (イメージ):

```html
<templrx-external data-name="Tooltip" data-props='{"text":"記事を共有する"}'>
	<button type="button">共有</button>
</templrx-external>
```

中身 (TS):

```ts
import tippy from "tippy.js"
import type { Tooltip } from "templrx:types"

export default defineExternal<Tooltip>((host, props, { onUpdate, onUnmount }) => {
	const t = tippy(host.firstElementChild!, { content: props.text })
	onUpdate(prev => {
		if (props.text !== prev.text) t.setContent(props.text)
	})
	onUnmount(() => t.destroy())
})
```

- 子要素は Go (templ) が描画し、最初から `host` の中に入っている。TS はそこに振る舞いを付けるだけ
- `host` は `display: contents` にして、レイアウトに影響させない。そのため、ライブラリには `host` ではなく子要素を渡す
- `text` が Go 側で変わると `onUpdate` が呼ばれ、tooltip の文言を差し替える
- `host` の中身の持ち主が、子要素の有無で変わる
  - 子要素なし (MarkdownEditor): 中身は TS (ライブラリ) のもの。morph は中に触れない
  - 子要素あり (Tooltip): 中身は Go のもの。morph は子要素を普通に更新する。TS は子要素を書き換えない
- 原則: Go が描画しているものの状態は、Go のコンポーネントで持ち、Go のコンポーネントで変える。External は、ユーザーの操作で何が起きたかをイベントの props で Go に伝えるだけ
  - 子要素のない External (エディタ) は、中身の DOM はライブラリのもの。ただし Go で使う値 (本文など) は `onChange` で Go の state に同期させる
- 並べ替え (SortableJS) のように、ライブラリが子要素を動かす場合も、並び順の正解は Go の state にする
  - ライブラリが DOM だけを動かして state を直さないと、次の再描画で state どおりの順に戻ってしまう
  - そこで、移動を `onMove` で Go に伝え、Go が state を並べ替え、再描画 + morph で DOM を揃える
  - Vue / React (仮想 DOM 方式) では、ライブラリが動かした DOM を一度元に戻す必要がある。templrx の morph は実際の DOM と新しい HTML を直接比べるので、戻さなくても一致する可能性が高い (要確認)

```templ
templ Sortable(onMove func(from, to int)) {
	@templrx.External("./sortable.ts") {
		{ children... }
	}
}

templ TodoList(initial []string) {
	{{ items := templrx.State(initial) }}
	@Sortable(func(from, to int) { items = move(items, from, to) }) {
		for _, it := range items {
			<li>{ it }</li>
		}
	}
}
```

```ts
export default defineExternal<Sortable>((host, props, { onUnmount }) => {
	const s = Sortable.create(host, {
		onEnd(e) {
			props.onMove(e.oldIndex!, e.newIndex!) // 並べ替えは Go の state で行い、morph で反映する
		},
	})
	onUnmount(() => s.destroy())
})
```

- 値を変換するだけの処理 (ハイライト、markdown) は、サーバで Go のライブラリを使うか、結果を描画する External にする

配布:

- External は Go のモジュールとして配れる。よく使うライブラリは、利用者が TS を書かずに `go get` だけで使える
- Web Components 製のライブラリはそのままタグで使える。React / Vue 専用は使えない
- 将来: コンパイラが npm の `.d.ts` を読み、External なしで直接呼ぶ

ブラウザの API との役割分担:

- ブラウザの API: Go から型付きで直接呼ぶ。WebIDL (ブラウザの API の公式な型定義) から Go のバインディングを生成する (Rust の web-sys と同じ方法)
  - 定義の出どころが公式の仕様なので、npm のライブラリのような「エコシステムを育てる」問題が起きない
  - 最初は頻出の API だけを手で用意し、後から生成に切り替えてもよい
- npm のライブラリ: External で TS を書く
- どちらにも当てはまらないもの: 型なしの逃げ道

## 5. 仕組み (暫定)

### 5.1 全体像

```
利用者が書くもの   .templ (コンポーネント) / ハンドラ / ライブラリとのつなぎの .ts
───────────────────────────────────────────────
templrx            templrx generate (コンパイラ) / ブラウザのランタイム / templ 用の API
───────────────────────────────────────────────
下で使うもの       templ / Turbo・idiomorph (ブラウザ側) / hotwire-go の turbo (サーバ側の補助)
```

- templ と hotwire を土台にする。どちらも fork しない
- 既存の templ のプロジェクトへの導入で足すのは 2 つだけ
  - ビルドの流れに `templrx generate` (Tailwind の CLI を足すのと同じ感覚)
  - レイアウトに `@templrx.Head(...)` の 1 行
- ハンドラ、静的ファイルの配信、ルーティングは変えない

### 5.2 動きの流れ

1. 初回表示: ハンドラが普通に templ を描画する。`templrx generate` が手を加えた生成コードが、templrx のコンポーネントの位置に境界の目印・props・状態を書き出す
2. 起動 (hydration): `templrx.gen.js` の中のランタイムが目印を見つけ、JS に変換されたコンポーネントの関数を、復元した props と状態で実行し、クロージャを DOM に結び付ける
3. 操作: イベント → クロージャ → state への代入 → コンポーネントの関数を再実行 → morph で反映。サーバとの通信はない
4. サーバとのやり取り: form / link → ハンドラ → HTML → Turbo が反映する。同じコンポーネントなら state は残る

```mermaid
sequenceDiagram
	actor U as ユーザー
	participant R as templrx ランタイム (ブラウザ)
	participant C as コンポーネント (JS)
	participant T as Turbo (ブラウザ)
	participant S as ハンドラ (サーバ)

	Note over U,S: 1. 初回表示
	U->>S: GET /articles
	S->>S: templ で描画 (生成コードが props と状態を書き出す)
	S-->>R: HTML

	Note over U,S: 2. 起動 (hydration)
	R->>C: props と状態を復元して関数を実行
	C-->>R: クロージャを DOM に結び付ける

	Note over U,S: 3. 操作 (サーバとの通信なし)
	U->>R: クリック
	R->>C: クロージャを呼ぶ
	C->>C: state に代入
	C->>C: 関数を再実行
	C-->>R: 新しい HTML
	R->>R: morph で反映

	Note over U,S: 4. サーバとのやり取り
	U->>T: form を送信
	T->>S: リクエスト
	S-->>T: HTML (またはリダイレクト)
	T->>T: morph / 置き換えで反映
	T-->>R: DOM が変わった
	R->>C: 新しいコンポーネントは mount、同じものは state を残す
```

### 5.3 templrx の部品

#### 5.3.1 templrx generate (コンパイラ)

templ の生成コードを読み、サーバ用とブラウザ用の両方を仕上げる。中心は Go から JS へのコンパイラで、束ねる部分 (バンドル) は esbuild に任せる。

- コマンド名は `templ generate` の対にした (`templ generate` → `templrx generate`)。生成コードへの手入れ・JS・TS の型をまとめて「生成する」

サーバ用 (`_templ.go` に手を加える):

- templrx の機能 (`templrx.State`、`templrx.OnClick`、`templrx.External` など) を使う関数を「ブラウザで動くコンポーネント」と判定する
- その関数の生成コードの描画の最初に、境界の目印・props・状態を書き出す処理を差し込む。描画の最中に書き出すので、後処理 (ミドルウェアなど) は要らない
- templrx を導入すると templ の生成物が書き換わるのは自然なこととして受け入れる
- `templrx.State` を `if` / `for` の中で呼んでいたらエラーにする

ブラウザ用 (`templrx.gen.js` を作る):

- コンポーネントを JS に変換する。自前のコンパイラで、GopherJS は参考にする。WASM は使わない (出力が大きい)
- 対象をコンポーネントのコードに絞り、出力を小さくする
- state への代入の箇所に、画面の更新処理を差し込む
- goroutine / channel も扱う。コンポーネントの寿命に合わせた ctx で止める (structured concurrency)。reflect は後回し
- templ のランタイムは、templrx の代替実装に差し替えて変換する
  - 本物は `reflect`・`net/http`・`html/template` などに依存していて重い
  - 生成コードが呼ぶ API は約 25 種類で、ほぼ「エスケープしてバッファに書く」処理 (kakkky.dev で集計)
  - リスク: `templruntime` は内部寄りの API で、バージョンで変わりうる。対応範囲を明示して追従する
- External の TS、templrx のランタイム、Turbo、idiomorph と一緒に 1 本に束ねる
- External の関数のシグネチャから TS の型 (`templrx:types`) を生成する

#### 5.3.2 ブラウザのランタイム

- hydration と、再描画 + morph を担う
- 遷移をまたいだ状態は主流 (React / Svelte) に合わせる
  - 同じコンポーネント (位置と key が同じ) なら残し、違えば作り直す。初期値はマウント時だけ使う
  - 逃げ道: key (強制的に作り直す)、`templrx.Persist(初期値)` (遷移をまたいで残す)
- コンポーネントの境界と External の箱を custom element にする。Turbo が後から差し込んだ HTML の中でも、DOM に入ればブラウザが mount を、外れれば unmount を呼ぶ

#### 5.3.3 templ 用の API

- 利用者が templ の中で使うもの: `templrx.State`、`templrx.Persist`、`templrx.OnClick` などのイベント、`templrx.External`、`templrx.Head`
- `templrx.Head(src)`: `templrx.gen.js` を読み込む `<script>` と、Turbo の設定の meta (`turbo-refresh-method` を morph にする、など) を出す
- 利用者は hotwire を意識しない。frame / stream が担っていた用途は、templrx のコンポーネント中心の API で提供する
  - form の送信後に複数の箇所を更新する: 不要。リダイレクト → ページ全体を morph で反映する。同じコンポーネントなら状態も残る
  - ページの一部だけの遷移 (パネル内のページ送りなど): frame を包む (例: `@templrx.Frame("comments") { ... }`)。Turbo はページ全体の応答から該当する frame をブラウザ側で切り出すので、サーバ側の対応は必須ではない
  - 遅延読み込み: frame の `loading="lazy"` を包む (例: `@templrx.Lazy("/comments")`)
  - サーバからの push: stream と SSE を包む。「この id の DOM を置き換える」ではなく、「このコンポーネントに新しい props を送る」というコンポーネント中心の形にしたい。ここだけはサーバ側の API (ハンドラの登録など) が要る
- 内部で hotwire-go の `turbo` パッケージを使う (meta や frame のタグの出力、push の `StreamBroker` と SSE)
  - `stimulus` は templrx が置き換える対象なので使わない。`view` も不要
  - 注意: hotwire-go は `go-redis` と `miniredis` を通常の依存に持つので、利用者のモジュールグラフにも入る

#### 5.3.4 CLI

コマンドは 3 つ。普段使うのは `templrx dev` と `templrx build` で、`templrx generate` はその中で使われる部品。Next.js の `next dev` / `next build` と同じ位置づけ。

- `templrx dev`: 開発用。1 つ起動しておけば、保存するだけで反映される
- `templrx build`: 本番用。`templ generate` → `templrx generate` → `go build` を順に実行する
- `templrx generate`: 生成コードへの手入れと、`templrx.gen.js`・TS の型の出力。既存のビルドの流れ (Makefile、Dockerfile、`go:generate` など) に組み込みたい人向け

**開発 (`templrx dev`)**

1. `.templ` / `.ts` / `.go` を監視し、変更に応じて次を実行する
   - `.templ` を変えた: `templ generate` → `templrx generate` (生成コードへの手入れと `templrx.gen.js` の作り直し) → サーバを再起動 → ブラウザを再読み込み
   - `.ts` だけを変えた: `templrx generate` (`templrx.gen.js` だけ作り直す) → ブラウザを再読み込み。サーバの再起動はない
   - `.go` を変えた: サーバを再起動 → ブラウザを再読み込み
2. `templ generate` と `templrx generate` の順番を `templrx dev` が保証する。`templ generate --watch` を別に動かすと、手入れした生成コードが上書きされるので、併用しない
3. ブラウザの自動再読み込みは、templ の `-proxy` と同じ仕組み
4. `templrx.gen.js` はデバッグ用の source map 付きで出力する

**本番 (`templrx build`)**

1. `templ generate`: サーバ用の Go を作る
2. `templrx generate`: 生成コードに手を入れ、`templrx.gen.js` を作る
3. `go build`: バイナリを作る
4. `templrx.gen.js` は、既存の静的ファイルと同じように配信する (`//go:embed` で埋め込んで `http.FileServer` で配る、など)。ここは利用者の既存の仕組みに任せる

**生成物の置き場所と形**

```
myapp/                          (Go のモジュールの root)
  go.mod
  tsconfig.json                 ← templrx generate (なければ初回だけ作る)
  templrx.gen.js                ← templrx generate (毎回)
  templrx.gen.d.ts              ← templrx generate (毎回)
  app/articles/
    tag_filter.templ            (利用者が書く)
    tag_filter_templ.go         ← templ generate → templrx generate が手を加える (毎回)
    markdown_editor.templ       (利用者が書く)
    markdown_editor_templ.go    ← templ generate → templrx generate が手を加える (毎回)
    markdown_editor.ts          (利用者が書く)
```

- `xxx_templ.go`
  - 場所: `.templ` の隣。形: Go のコード (templ の生成物に、templrx が書き出しの処理を差し込んだもの)
  - git に入れるかは、これまでどおり利用者が決める
- `templrx.gen.js`
  - 場所: 既定はモジュールの root に平置き。既存の静的ファイルの置き場所に出したい場合は `-o` で変える (`templrx generate -o ./static`)
  - 形: ES module の JS 1 本 (templrx のランタイム、Turbo、idiomorph、Go から変換したコンポーネント、External の TS をすべて含む)
  - Tailwind の CSS と同じく、既存の静的ファイルの仕組みで配信する
- `templrx.gen.d.ts`
  - 場所: 既定はモジュールの root に平置き。形: TS の型定義。`"templrx:types"` (External の props の型) と `"templrx"` (`defineExternal` などの API の型) を宣言する
- `tsconfig.json`
  - 場所: モジュールの root。形: `.ts` と `templrx.gen.d.ts` を読み込む最小限の設定
  - TS の LSP が型を読めるようにするためのもの。すでにあれば触らない (足りない設定は警告で知らせる)。git に入れる
- 名前と目印: 生成物は、生成物だと一目で分かる名前にする (Go の `_gen.go` / `.pb.go` / `_templ.go`、TS の `.gen.ts` などの慣例)
  - templrx が作るファイルは `.gen.js` / `.gen.d.ts`
  - すべての生成物の先頭に `// Code generated by templrx. DO NOT EDIT.` を入れる (Go の公式の規約。gopls や golangci-lint はこれを見て生成物と判断する)
  - `_templ.go` は templ の名前のまま。先頭の 1 行を `// Code generated by templ and templrx. DO NOT EDIT.` のように書き換え、templrx が手を加えたことを示す
- git の扱い: templrx が生成するもので、必ず git から外すべきものはない。すべて `_templ.go` と同じく、git に入れるかは利用者が決める
  - `_templ.go` を git に入れているチームなら、templrx の手入れも一緒に入るのが自然
  - `templrx.gen.js` は Tailwind の CSS と同じ扱い (入れるか、CI で作るかはチーム次第)
  - `templrx.gen.d.ts` を git に入れておけば、clone 直後に `templrx generate` を実行しなくても、エディタで TS の型が効く
  - templrx は `.gitignore` を書き換えない

**設定はコマンドのオプションだけ**

- 設定ファイルは持たない。templ 自体が設定ファイルを持たず、CLI のオプションだけで動くので、それに揃える
- 置き場所の推測もしない。既定はモジュールの root に平置きで、変えたい人がオプションで指定する
  - `-o`: 出力先のディレクトリ。`templrx.gen.js` と `templrx.gen.d.ts` を並べて出す
  - 公開用のディレクトリを指定すると型定義も公開されるが、中身は External の props の型だけなので問題はない。気になる場合に備え、型定義だけを別の場所に出すオプションは後から足せる
- オプションは、Makefile・Taskfile・`//go:generate` の行に書いておく (templ の利用者がすでにしているのと同じ)

```go
//go:generate templrx generate -o ./static
```

**npm のパッケージ**

External で JS ライブラリ (`codemirror` など) を使う場合の依存の扱い。

- 標準の形 (`package.json` + `node_modules/`) に乗る。独自のキャッシュやロックファイルは作らない
  - 一番の理由は、エディタで TS の型を効かせるため。TS の LSP が npm のパッケージの型を読めるのは、基本的に `node_modules/` にあるときだけ
  - templrx は esbuild の Go API で `node_modules/` から解決して、`templrx.gen.js` に束ねる
  - Renovate や Dependabot など、npm の生態系の道具もそのまま使える
- 入れる手段は 2 段階
  - 最初: npm / pnpm / bun など、利用者の好きなパッケージマネージャで入れる。ロックファイルもそのパッケージマネージャのもの
  - 後で: Node のない人向けに `templrx add codemirror` を用意する。Go で npm のレジストリから取得し、同じ `package.json` / `node_modules/` に書き込む (Bun や Deno と同じ考え方)。どのロックファイルの形式に合わせるかは、そのときに決める
- npm のパッケージが要るのは External で JS ライブラリを使う場合だけ。templrx のコンポーネントだけで済むプロジェクトでは、`package.json` も Node も要らない


## 6. 未決の論点

検証が要るもの:

- templ のランタイムの代替実装で、生成コードがブラウザで動くか
- hydration でクロージャを DOM に結び付ける仕組み (`templrx.OnClick` がブラウザでは「クロージャを登録して目印の属性を返す」形で成り立つか)
- 再描画 + morph で性能が足りるか
- ライブラリ (SortableJS など) が動かした DOM を元に戻さなくても、state の更新 + morph で正しく揃うか
- `templrx generate` が `_templ.go` に書き出しの処理を差し込む方法 (templ の生成コードのどこに、どう差し込むか)。templ のバージョンによる生成コードの違いへの追従
- Turbo 8 が内部に持つ idiomorph を外から呼べるか。呼べなければ、templrx のランタイムに idiomorph を別に同梱する

設計が要るもの:

- 入れ子のコンポーネントの hydration: 親の再描画で子も作り直されるので、状態の埋め込みと復元は一番外側だけでよいか。子の state をどう引き継ぐか
- props も直列化して埋め込むので、大きなデータ (`tags` など) があると HTML が膨らむ
- External の双方向の値の同期を短く書くか (`templrx.Bind(&body)` のような、Svelte の `bind:value` に当たるもの)
- Go から External のメソッドを命令的に呼ぶ方法 (`editor.Focus()` など。interface を宣言して ref で受け取る形が候補)
- External を Go のモジュールとして配る場合、その External が必要とする npm の依存を、利用者のプロジェクトの `package.json` にどう伝えるか
- 本当に必要になったら、JS の関数を型付きで呼ぶ仕組み (function) を足すか
- ブラウザの API のバインディングを、どこまで手で用意し、いつ WebIDL からの生成に切り替えるか
- Go の値を JS でどう表現するか (JS に近い表現にすれば、External との受け渡しの変換がほぼ不要になる)
- 状態の中身の書き換え (`items[i].Done = true`) も検知するか
- イベントの後は、state が変わらなくても再描画して DOM を state に揃え直すか (方向性としては揃え直す)
  - 例: Sortable の移動を Go が受け付けなかった場合、state は変わらず DOM だけが動いたまま残る
  - React の controlled component や Elm は揃え直す。Vue / Svelte は揃え直さず、ずれが既知の落とし穴になっている
  - 「Go の state が正」という原則に合うのは揃え直す側
- イベントのハンドラに、引数のない関数 (`func()`) も渡せるようにするか (渡せないと `func(_ dom.MouseEvent)` と書くことになる)
- input の値と state の双方向の同期を短く書くか (External と同じく `templrx.Bind(&q)` のようなもの)
- リストの項目に key (id) を付けて、morph が要素を「移動」として扱えるようにする仕組み
- frame / stream の用途を包む API の設計 (部分遷移、遅延読み込み、push)。特に push を「コンポーネントに新しい props を送る」形にする方法
- JS を 1 つに束ねるか、コンポーネントごとに分けて必要なものだけ読み込むか (ページが増えると、1 つにまとめた JS は大きくなる)
- 基本部品 (ボタン、ダイアログなど) の集まりをどうするか

## 7. 退けた案

- Server Action: front にサーバの概念を持ち込む
- 独自のテンプレート構文: LSP を自前で作る必要がある
- Go の DSL で HTML を組み立てる (gomponents 風): HTML らしさが失われる
- 手書きの JS binding パッケージを配る: エコシステムを一から育てることになる
- WASM / GopherJS をそのまま使う: 出力が大きい
- hotwire-go を利用者に直接使わせる (frame / stream が必要なら import してもらう): 「templrx のコンポーネント」と「Turbo の DOM の id」の 2 つの考え方を行き来することになる
- Alpine.js / Datastar: 式が文字列で型がない
- Stimulus の延命: 命令的な DOM 操作が残る
- JS との境界を widget / action / function の 3 つにする: 概念が増えて扱いにくい。1 つに寄せた
- 状態を独自の型にして `Get()` / `Set()` で変更する (React / Solid 風): 冗長になる。型エイリアスにして解決した
- コンポーネントを struct + `View()` メソッドにし、`templrx.Mount` / `templrx.Root` で置く: 使う側が「templ のコンポーネント」と「templrx のコンポーネント」を区別することになる。`@TagFilter{...}` で置く案や、入口の templ 関数を手で書く案も、同じ理由で退けた。普通の templ 関数で templrx の機能を使う形にした
- イベントを汎用の `templrx.On(templrx.Click, func(e dom.MouseEvent) {...})` で結び付ける: 関数が 1 つで済むが、`templrx.OnClick(...)` の方が読みやすい。関数が増える点は WebIDL からの生成で解決する
- サーバ側の仕込みを `_templrx.go` として別ファイルに置く: Go では同じ名前の関数を 2 つ定義できず、templ の生成物との関係も分かりにくくなる
- `templrx.Render` で描画し、JS を HTML に直接埋め込む / 生成した `templrxbundle/` パッケージを blank import してバイナリに埋め込む: 既存の templ のプロジェクトは静的ファイルを自分で配信しているので、Tailwind の CSS と同じく静的ファイルとして扱う方が自然。ハンドラも変えずに済む
- JS の配信用のルートの登録 (`templrx.Assets()`) / 今のページの URL に目印を付けて JS を取りに行く (`?_templrx=app.js`): 静的ファイルとして扱うので不要
- サーバ側の仕込みを実行時に行う (`templrx.Render` やミドルウェアが、描画後の HTML に目印を差し込む): 後から HTML を書き換える仕組みは不自然。生成コードに手を加えない限り props を拾えない。templrx を導入すれば templ の生成物が書き換わるのは自然なこととして、`templrx generate` が `_templ.go` に手を入れる形にした
- コンポーネントの中で境界と props を明示させる (`{ templrx.Root(ctx, tags)... }`): props の渡し忘れが起きる
- 設定ファイル (`templrx.yaml`) で置き場所を変えられるようにする: templ は設定ファイルを持たないので、CLI のオプションに揃える
- `templrx.gen.js` の既定の置き場所を推測する (`./static/` など): プロジェクトごとに違い、推測は外れやすい。root に平置きし、`-o` で変える形にした
- npm のパッケージを独自のキャッシュ (`~/.cache/templrx/`) と独自のロックファイル (`templrx.lock`) で管理する: TS の LSP が型を見つけられず、エディタの体験が落ちる。npm の生態系の道具も使えない
- npm のパッケージを CDN (esm.sh) + importmap で読み込む: TS の LSP はリモートの型を取りに行かない。本番が外部の CDN に依存する
- コマンド名を `templrx bundle` にする: 中身は生成コードへの手入れ・JS へのコンパイル・束ね・型の生成で、bundle は「束ねる」部分しか表さない
- 生成物 (`_templ.go`) を隠す (`.gitignore` で隠す、または `templ generate -stdout` でキャッシュに書いて `go build -overlay` でビルドする): templ のプロジェクトにあと載せするとき、既存の流れを変えさせることになる。生成物の置き場所は templ の流儀に従う
- state をタグで宣言する (`templrx:"state"` / `state:""`): キーは役割で付けたいが、`state:""` は値が空で不格好
- 書き込みからの state の推論: 宣言して明示したい
- External の TS をタグ (`ts:` / `templrx:` / `src:`) で指す: 関数ベースにしたので、`templrx.External("./x.ts")` の引数で指す形にした
- External のライフサイクルを返り値 (`return { update, destroy }`、Svelte の action 風) で表す: 返り値の意味が読み取りにくい。`onUpdate` / `onUnmount` で登録する形にした
- `onUpdate` に新しい値を渡す (Svelte の action 風): 外側の `props` が mount 時の値で固定され、古い値を掴む罠が生まれる。`props` を常に最新にし、`prev` を渡す形にした
- External のライフサイクルの名前を destroy にする (Svelte 風): 描画のライフサイクル (mount / update / unmount) に揃えた
- External をクラスで書く (Lit / Stimulus 風): 登録する形の方が、必要な段階だけを上から順に書ける
- TS で書くコンポーネントを widget / Island / Script と呼ぶ: widget は振る舞いだけのもの (tooltip) に合わず、Flutter の意味と紛らわしい。Island は Astro の「静的なページの中の対話的な島」と意味がずれる。Script は templ の `script` と紛らわしい

## 8. 参考・競合

参考:

- Svelte 5 (runes)、Solid、Qwik (resumability)、Leptos / Dioxus
- Rust の web-sys (WebIDL からブラウザの API のバインディングを生成)
- Svelte の `use:action`、LiveView の `phx-update="ignore"`、Astro の `transition:persist`
- [GopherJS](https://github.com/gopherjs/gopherjs)、[go-echarts](https://github.com/go-echarts/go-echarts)

競合・近いもの (WASM 系が多い):

- [gsx](https://github.com/gsxhq/gsx): JSX 風の Go のテンプレート。サーバ側のみ
- [vango](https://pkg.go.dev/github.com/vango-go/vango): サーバで状態を持つ LiveView 型。islands と WASM もある
- [vane](https://pkg.go.dev/github.com/filipejohansson/vane): Go + WASM、JSX 風のフロントエンドフレームワーク
- [VJftw/vigor](https://github.com/VJftw/vigor): SolidJS の考え方を Go + WASM で
- [Nu11ified/golem](https://pkg.go.dev/github.com/Nu11ified/golem): Go + WASM のリアクティブな Web フレームワーク
- [ForgeUI](https://pkg.go.dev/github.com/xraph/forgeui): gomponents ベースの SSR 優先 UI フレームワーク
- [GoWebComponents](https://pkg.go.dev/github.com/monstercameron/GoWebComponents/v4): Go + WASM の React 風コンポーネント

templrx の差別化: WASM ではなく JS に変換する / サーバは状態を持たない / templ に乗る。

## 9. 命名

- `github.com/kakkky/templrx`。templ をリアクティブにする (templ + rx)
  - templ 専用であることを名前で示す。templ の拡張なので「templ + 何か」の形にした
  - rx は Reactive Extensions (RxJS、RxGo など) の略として広まった表記。やり方 (ストリームか代入か) は問わず、「templ をリアクティブにした」という意味で使う
  - GitHub に同名のリポジトリはない (2026-12-04 時点)
- 経緯
  - 最初は `vivid` (Go で生き生きとした UI を作る) にしていたが、templ 専用であることを名前に含めることにした
  - templx: Go では x が「実験的な拡張」を意味し (`golang.org/x`)、templ-go の organization に `templ-go/x` もあって紛らわしい
  - templive: 響きが気に入らなかった
  - templfx: FX 投資や Uber の DI フレームワーク `uber-go/fx` に見える
  - templux: 「templ-ux」と「temp-lux」の区切りが分かりにくい
