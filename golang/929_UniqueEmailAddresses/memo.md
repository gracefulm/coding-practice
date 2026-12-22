# 929. Unique Email Addresses

<https://leetcode.com/problems/unique-email-addresses/description/>

## Step1

- 各メールアドレスを正規化（ローカル部の `+` 以降を捨て、`.` を消す）して、`map[string]struct{}` で重複を除いた
- `@` がちょうど1つでない入力は数えずに飛ばした
  - 制約では `@` はちょうど1つと保証されているので、実際には起きない
  - 実務なら黙って飛ばすとバグが見えにくい。制約を信頼して検査しない／error を返す／1件として数える、のどれにするかは仕様次第

### 振り返り（セルフレビューで気づいた点）

- rune を `string(r) == "+"` と文字列に変換して比べていた。`switch r { case '+': ... case '.': ... }` と rune のまま比べればよい
- `fmt.Sprintf` の return が `+` の分岐とループの後の2箇所で重複していた
- 標準ライブラリで書ける
  - `strings.Cut(email, "@")` でローカル部とドメインに分ける。`strings.Split` と違って slice を確保しない
  - `strings.Cut(local, "+")` で `+` 以降を捨てる
  - `strings.ReplaceAll(local, ".", "")` で `.` を消す
  - 仕様がそのままコードに表れて読みやすい
- 件数のカウンタ `numUnique` は不要。`len(seen)` で取れる。別に持つと map と数がずれる危険が残る
- `[]rune` は不要
  - `+`・`.`・`@` はすべて ASCII。UTF-8 では複数バイトの文字の途中に ASCII のバイトは現れないので、バイト単位で扱っても安全
  - 組み立てが必要なら `strings.Builder` で足りる
- 2つの文字列をつなぐだけなら `fmt.Sprintf` より `local + "@" + domain` のほうが軽く読みやすい
- 細かい点
  - L16 で外側の `ok` と同じ名前を再宣言していた。動作に問題はないが紛らわしい
  - テストがなかった。`+` がない、`.` がない、`+` の後ろに `.` がある、ドメインに `.` がある（消してはいけない）といったケースを確認したい

### 計算量

- n = `len(emails)`、L = メールアドレスの最大長とする
- 制約: n ≤ 100、L ≤ 100
- 時間計算量: O(n · L)
  - 各アドレスの正規化が O(L)、map の参照・登録もキー長に比例して O(L)
  - 見積もり: 100 × 100 = 10^4 回程度で一瞬
- 空間計算量: O(n · L)
  - map のキーに正規化後の文字列を全件分持つ

## Step2

- step1からの変更点
  - `strings.Cut` と `strings.ReplaceAll` で正規化を書き直した。仕様（`+` 以降を捨てる、`.` を消す）がそのままコードに表れる
  - 件数は `len(seen)` で取り、カウンタをやめた
  - `[]rune` と `fmt.Sprintf` をやめ、`local + "@" + domain` で連結した
- `strings.Cut` は最初の `@` で分けるだけなので、`strings.Contains(domain, "@")` も確認し、`@` がちょうど1つでない入力を弾くという step1 の条件に揃えた

### 他の人のPR/コメントを読んで

- 不正な入力を黙って飛ばしてよいかは、使い道によって変わる
  > データサイエンス目的の研究で、バッチで統計処理をしているならば、むしろ落ちて欲しいんですよね。そういう意味で状況次第です。
  - 参考: <https://github.com/syoshida20/leetcode/pull/20#discussion_r2079714768>
  - 実際のシステムでは、ユーザーの入力は別途バリデーションが必要だと示せると良い（<https://github.com/hroc135/leetcode/pull/14#discussion_r1727145648>）
  - この関数は件数を返すので、飛ばした分だけ答えが小さくなり、呼び出した側は気づけない
    - 統計処理やバッチ処理なら、エラーで止まるほうが安全。`(int, error)` を返す
    - 既存の DB を集計するような場面なら、飛ばすのもあり。その場合は飛ばした件数をログに出したい
  - 今回は LeetCode の制約で `@` がちょうど1つと保証されているので、飛ばすことにした
- step2 の `@` の検査は、実際のメールアドレスの仕様（RFC 5322）とずれている
  - RFC を確認しに行くのも重要（<https://github.com/syoshida20/leetcode/pull/20#discussion_r2079974696>）
  - ローカル部をダブルクオートで囲めば `@` を含められる。例: `"a@b"@example.com` は有効（<https://github.com/hroc135/leetcode/pull/14#discussion_r1722587921>）
    - `strings.Contains(domain, "@")` は、このような有効なアドレスを弾いてしまう
    - `strings.Cut` は最初の `@` で分けるので、ローカル部とドメインの境目を間違える。分けるなら最後の `@`（`strings.LastIndex`）
  - つまり step2 の検査は、LeetCode の制約の範囲で念のため確認しているだけで、実際のアドレスの検証としては正しくない
  - `.` を消す・`+` 以降を捨てる規則も RFC にはなく、Gmail など一部のサービス独自の挙動。実際のシステムでこの正規化をかけると、別人のアドレスを同じものとして扱う可能性がある
- 実務での検証は、しっかりテストされたライブラリに任せるのも手（<https://github.com/hroc135/leetcode/pull/14#discussion_r1726557237>）
  - Go なら標準ライブラリの `net/mail.ParseAddress` が RFC 5322 に沿って解析してくれる

## Step3

- step2の実装を練習

## Step4

- レビューを元に書き直した
  - [レビューコメント](https://github.com/gracefulm/coding-practice/pull/17#discussion_r4927032882)

> 比較を目的として正規化する場合は canonicalize と呼ぶようです。

- `normalizeEmail` を `canonicalizeEmail` に、`normalizedEmail` を `canonicalEmail` に変えた
- normalize と canonicalize の違い
  - normalize: データを決まった形に整えること全般（表記揺れをなくす、小文字にそろえるなど）
  - canonicalize: 同じものとみなす値を、比較できるように1つの代表の形（canonical form）にそろえること。canonical URL や `filepath.Clean` など
  - 今回は「同じ宛先に届くアドレスを1つの代表に寄せて、重複を数える」処理なので canonicalize のほうが意図に合う

### `+` と `fmt.Sprintf` の使い分け

- [レビューコメント](https://github.com/gracefulm/coding-practice/pull/17#discussion_r4927099698)

> + の数が多くなってきたら fmt.Sprintf を使ったほうが良いと思います。今回の場合は + のほうが読みやすいように思いました。

- [Google Go Style Guide](https://google.github.io/styleguide/go/best-practices#prefer-fmtsprintf-when-formatting) では、書式つきで複雑な文字列を組み立てるときは `fmt.Sprintf` を勧めている。`+` を並べると完成形が見えにくくなるため
- 使い分け
  - 2〜3個をつなぐだけなら `+`。性能の面でも読みやすさの面でもこちらがよい
  - 連結する数が増えたり、書式を指定したりするときは `fmt.Sprintf`。書式文字列を見れば完成形が分かる
  - スタイルガイドは唯一の正解ではないので、自分の基準を持ちつつ、最終的にはチームの書き方に合わせる
- 今回は3つをつなぐだけなので `local + "@" + domain` のままにした
