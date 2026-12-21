# 387. First Unique Character in a String

<https://leetcode.com/problems/first-unique-character-in-a-string/description/>

## Step1

- 1回目のループで、各文字の出現回数をmapに数える
- 2回目のループで、先頭から見て出現回数が1の文字の位置を返す。なければ-1

### 計算量

- 時間: O(n)
  - ループ2回で、map操作は約 2n 回
- 空間: O(1)（文字は英小文字の最大26種類）
  - ただし実装では O(n) になっていた
    - `make(map[byte]int, len(s))` で、中身は最大26なのに n 個分の容量を最初に確保していた
    - `[]byte(s)` はコピーを作ると思っていたが、作られていなかった
      - `go build -gcflags=-m` で `zero-copy string->[]byte conversion` と出る
      - 変換後のスライスを書き換えないので、コンパイラが元の文字列のメモリをそのまま使う

### 実行時間の見積もり

- n の最大は 10^5 なので、map操作は 2 × 10^5 回
- 最初は1回 5ns として約 1ms と見積もった
- 実測（Apple M2 / Go 1.26.2、最悪ケース）は約 2.9ms で、メモリ確保は 2.4MB
  - `map[byte]int` の読み書きは1回あたり約 15ns で、`int` キーの場合（約 7ns）より遅い
  - `make(map[byte]int, 10^5)` の確保だけで約 0.24ms、2.4MB かかっていた

### レビューで指摘されたこと

- `[]byte(s)` は不要。`s[i]` で byte を取り出せる
- `if c, ok := letterToCount[b]; ok && c == 1` の `ok` は不要
  - 2回目のループで見る文字は必ずmapに入っている
  - 存在しないキーはゼロ値を返すので、`letterToCount[b] == 1` で十分
- 英小文字だけなら `[26]int` の配列を使える。ハッシュ計算もメモリ確保もなく速い

### 次に考えること

- Unicode が入力に含まれる場合
  - rune 単位で数える必要がある
  - 返す位置はバイト位置か文字位置かを決める必要がある
- 「最初に出てきた位置」を記録すれば、2回目のループを n 回から26回に減らせる

## Step2

### counting

- Step1 の map を `[26]int` の配列に置き換えた
  - 制約が英小文字のみなので、添字は `s[i]-'a'` で 0〜25 になる
- `[]byte(s)` をやめ、`s[i]` で直接 byte を取り出す
  - コピーは最適化で消えていたが、変換が不要なことに変わりはない
- `ok` のチェックをやめ、`counts[s[i]-'a'] == 1` だけにした
- 計算量
  - 時間: O(n)
  - 空間: O(1)（26 × 8 = 208バイト）

### firstindex

- 1回目のループで、文字ごとに「最初に出てきた位置」を記録する
  - 2回目に出てきたら `repeated` にする
- 2回目のループは s ではなく26文字分だけ回し、位置が記録されている文字のうち最小の位置を返す
- s が非常に長くても、2回目のループが26回で済む
- 計算量
  - 時間: O(n)（1回目が n 回、2回目が26回）
  - 空間: O(1)

### 実測（Apple M2 / Go 1.26.2、n = 10^5 の最悪ケース）

| | 1回あたり | メモリ確保 |
|---|---|---|
| Step1（map） | 約 2.9ms | 2.4MB |
| counting | 約 0.16ms | 0 |
| firstindex | 約 0.10ms | 0 |

- 配列にしただけで約18倍速くなり、メモリ確保もなくなった
  - `var counts [26]int` は大きさが決まっていて関数の外に出ないので、ヒープではなくスタックに置かれる
  - `-benchmem` が数えるのはヒープへの確保だけなので 0 になる
- firstindex は2回目のループが26回で済む分、さらに速い
- ただし counting の方が単純で読みやすい。n = 10^5 ならどちらでも十分速いので、普段は counting で書く

## Step3

- Step2のcountingの実装を練習

## Step4

### 略語を使わない

- [レビューコメント](https://github.com/gracefulm/coding-practice/pull/18#discussion_r4992093999)
  - 参照先: <https://github.com/hemispherium/LeetCode_Arai60/pull/10#discussion_r2618518592>

> 英単語から文字を削って識別子にすると、読み手の認知負荷が上がる場合があります。原則としてフルスペルで記述することをお勧めします。

- firstindex の `idx` を `index` に変えた
- 基準
  - 単語の途中の文字を削った略語（`idx`、`cnt`、`str` など）は避け、フルスペルで書く
  - [Google C++ Style Guide](https://google.github.io/styleguide/cppguide.html#General_Naming_Rules): "Do not abbreviate by deleting letters within a word."
  - 広く知られた略語（API、JSON、DNS など）やチーム内で一般的な略語は使ってよい
  - `num`（number of）、`sum`、`max`、`min` のような prefix はよく見かけるので問題ない
  - スタイルガイドは唯一の正解ではないので、自分の基準を持ちつつ、最終的にはチームの書き方に合わせる

### firstindex のバグ修正

- 2回目のループで最小の位置を探す途中に `return idx` していた
  - `firstIndex` はアルファベット順（a〜z）に並んでいるので、「アルファベット順で最初の、1回だけ出てくる文字」の位置を返していた
  - 例: `"leetcode"` で 4（`c`）を返していた。正解は 0（`l`）
- `return` をやめて `result = index` で最小値を更新し、ループの後で返すように直した
- テストを書いていれば問題の例ですぐに気づけた。最小値・最大値を探すループでは、途中で return していないかを確認する
