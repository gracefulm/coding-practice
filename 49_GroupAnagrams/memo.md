# 49. Group Anagrams

<https://leetcode.com/problems/group-anagrams/>

## Step1

- アナグラム同士は文字を並び替えると同じ文字列になるので、各文字列をソートしたものをキーにしてグループ分けする
- `map[string][]string` に集めてから最後に値を取り出す方法ではなく、`ソート済み文字列 → groups のインデックス` を map で持つ形にした
  - 最後に map から詰め直すループが要らない
  - Go の map は走査順がランダムなので、map から集めると出力順が毎回変わる。インデックス方式なら入力で初めて出てきた順に並ぶ
- `groups` のキャパシティは最悪の場合（全部別のグループ）に合わせて `len(strs)` にした。全部同じグループになる入力では確保しすぎになる
- ソートには `[]rune` を使った
  - 制約は英小文字のみなので `[]byte` で十分。`[]rune` はデコードが必要で、メモリも 1 文字 4 バイトになる
  - `[]rune` なら Unicode が来ても正しく動く

### 計算量

- n = `len(strs)`、k = 文字列の最大長とする
- 制約: n ≤ 10^4、k ≤ 100
- 時間計算量: O(n · k log k)
  - 各文字列のソートが O(k log k)、map の参照・更新はキー長に比例して O(k)
  - 見積もり: 10^4 × 100 × log₂100 ≈ 10^4 × 100 × 7 = 7 × 10^6 回で、数 ms 程度
- 空間計算量: O(n · k)
  - map のキーと返り値の両方が全文字列分になる

## Step2

- step1からの変更点
  - `[]rune` を `[]byte` に変える
  - キーを作る処理を `sortString(s string) string` のようなヘルパー関数に切り出す

## Step3

- step2の実装を練習

## Step4

- レビューを元に書き直した
  - [レビューコメント](https://github.com/gracefulm/coding-practice/pull/15#discussion_r4837450515)

> sortedStrToIndex に詰めるループと、 groups に詰めるループを分離したほうが、見通しが良くなりそうだと思いました。

- step3 までは1つのループで「キーごとに集める」と「出力を組み立てる」を同時にやっていた
  - map の値が `groups` のインデックスという間接的な関係になり、`ok` の分岐や `len(groups) - 1` が必要だった
- step4 では「集める」と「詰める」を分けた
  - 集める: `map[string][]string` にキーごとに集めるだけ。存在しないキーの値は nil スライスで、nil にも `append` できるので分岐が要らない
  - 詰める: `slices.Collect(maps.Values(sortedStrToGroup))` で map の値を集めて返す（Go 1.23 以降）
- 詰める部分は、`make([][]string, 0, len(sortedStrToGroup))` に for ループで `append` する書き方もある。`slices.Collect` を採用した理由
  - 「map の値を集める」という意図が1行でそのまま読める
  - `slices.Collect` は nil スライスに `append` していくので事前確保しない（`$GOROOT/src/slices/iter.go`）。再確保は起きるが償却 O(g) で、ソートの O(n · k log k) に比べて無視できる
  - 確保回数まで気にする場面や、Go 1.23 より前の環境ではループ版を使う

### 計算量への影響

- 時間計算量は O(n · k log k) のまま
  - `slices.Collect` はグループ数 g（g ≤ n）に対して償却 O(g)。スライスのヘッダをコピーするだけなので、ソートに比べて無視できる
  - `m[k] = append(m[k], ...)` はコンパイラが map の操作1回にまとめる（`$GOROOT/src/cmd/compile/internal/walk/order.go`）。step3 は新しいキーで参照＋登録の2回だったので、むしろ少ない
- 空間計算量は O(n · k) のまま
  - 最後の時点で map と返り値の両方がグループのヘッダを持つので O(g) 増えるが、オーダーは変わらない

### Cons: 出力順

- Go の map は走査順がランダムなので、グループの並びが実行ごとに変わる
- LeetCode は順不同で可なので問題ない。step1 では入力順を保てることをインデックス方式の利点にしていたが、問題が求めていないなら読みやすさを優先する
- 入力順を保ちたい場合は、集めるループで初めて出てきたキーを `[]string` に記録しておき、その順に map から取り出して詰める（この場合は `slices.Collect` ではなくループで書く）
