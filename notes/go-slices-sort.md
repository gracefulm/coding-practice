# Go の slices.Sort の計算量

`slices.Sort` が最悪でも O(n log n) になる理由を、実装を読んでまとめる（Go 1.26.2 で確認）。

## 実装: pdqsort（pattern-defeating quicksort）

`$GOROOT/src/slices/sort.go`

```go
func Sort[S ~[]E, E cmp.Ordered](x S) {
	n := len(x)
	pdqsortOrdered(x, 0, n, bits.Len(uint(n)))
}
```

`pdqsortOrdered`（`$GOROOT/src/slices/zsortordered.go`）は、クイックソートをベースにして、状況に応じて3つのアルゴリズムを使い分ける。

| 状況 | 使うアルゴリズム | 理由 |
|---|---|---|
| 要素数 ≤ 12（`maxInsertion`） | 挿入ソート | 小さい配列では定数倍が小さく速い |
| 通常 | クイックソート | 平均 O(n log n) で実際に速い |
| 偏ったピボットが続いた | ヒープソートに切り替え | 最悪 O(n log n) を保証する |

```go
if length <= maxInsertion {
	insertionSortOrdered(data, a, b)
	return
}

// Fall back to heapsort if too many bad choices were made.
if limit == 0 {
	heapSortOrdered(data, a, b)
	return
}
```

## なぜ最悪でも O(n log n) になるか

- 普通のクイックソートは、ピボットの選び方が悪いと分割が偏り、最悪 O(n²) になる
- pdqsort は偏った分割が起きた回数を `limit` で数える
  - 初期値は `bits.Len(uint(n))` で、およそ log₂n 回
- `limit` が 0 になるとヒープソートに切り替わるので、最悪でも O(n log n)
- 「クイックソート＋ヒープソートへの退避」という考え方は introsort と同じ
- ソート済みや逆順のような入力のパターンを見つけると、ほぼ O(n) で終わる工夫もある

## ドキュメント上の保証

- `sort.Sort` のドキュメントには「O(n*log(n)) 回の Less/Swap 呼び出し」と書かれている
- `slices.Sort` のドキュメントには計算量が書かれていない
  - O(n log n) は実装から分かる性質で、仕様として約束されたものではない。ただし実質的には保証されていると考えてよい
- どちらも安定ソートではない。安定ソートが必要なら `slices.SortStableFunc` を使う
- `sort.Sort` のドキュメントには「多くの場合 `slices.SortFunc` のほうが書きやすく速い」とある

**ポイント: 面接で「何のソートを使っているか」と聞かれたら「pdqsort で、最悪 O(n log n)、安定ではない」と答える。**
