# 695. Max Area of Island

<https://leetcode.com/problems/max-area-of-island/description/>

## 制約

- `m == grid.length`
- `n == grid[i].length`
- `1 <= m, n <= 50`
- `grid[i][j] is either 0 or 1.`

## Step1

- BFSで島の大きさを探索して返す方法で実装
- 探索済みの陸地を0に変えていく方法もあるが、引数の破壊的な変更を避けるため、 visited で探索済みの陸地を管理するようにした。

### 計算量

- 時間計算量: O(m*n)
- 空間計算量: O(m*n)

## Step2

### bfs

- step1 を整理した
  - `resolve` は「解決する」の意味合いが強いので `calculateArea` に変更。問題文に合わせて `size` ではなく `area` に統一
  - マジックナンバー `1` を定数 `land` にした
  - 最大値の更新に組み込みの `max` を使った
  - 条件を反転して `continue` し、ネストを浅くした
- 時間計算量: O(m*n)
- 空間計算量: O(m*n)
  - `visited` が支配的

### dfs

- 再帰で「自分の1マス + 上下左右の面積」と書けるので、BFSより短い
- 範囲外・海・訪問済みは 0 を返すようにすると、呼び出し側の条件分岐が不要になる
- 再帰の深さは最大 m*n = 2500。一回の呼び出しで確保するスタックのサイズを100バイトと仮定すると...
  - 2500 * 100 = 25 * 10^4 = 250KB
  - Goのスタックのサイズの上限(maxstacksize)は1GB(64bit環境)のため問題なし
- 時間計算量: O(m*n)
- 空間計算量: O(m*n)
  - `visited` と再帰のスタック

### unionfind

- 隣り合う陸地を同じ集合にまとめ、集合の要素数を面積とする
- `(row, col)` を `row*numCols + col` で1次元の番号に変換する
- 左上から順に見るので、上と左だけ調べれば隣接する組をすべて網羅できる
- 経路圧縮と union by size で、1回の操作はならしでほぼ定数時間
- `visited` は不要だが、`parents` と `sizes` を持つ
- 時間計算量: O(m*n*α(m*n))
  - α はアッカーマン関数の逆関数で、実用上は定数とみなせる
- 空間計算量: O(m*n)
- この問題ではBFS・DFSのほうが単純。陸地が後から追加される問題（305. Number of Islands II など）で強みが出る

## Step3

- Step2のBFSの実装を練習
