# Go のスタックのサイズ

再帰を使うときに、スタックオーバーフローしないかを見積もるための知識をまとめる。
スタックとヒープの違いは [スタックとヒープ](go-stack-and-heap.md) を参照。

## 要点

| | 値 | 出典 |
|---|---|---|
| 最初のサイズ | 最小 2KB（Go 1.19 以降は過去の平均使用量をもとに決まる） | [Go 1.4][go1.4], [Go 1.19][go1.19], [stack.go][stack.go] |
| 足りなくなったら | 2倍以上の領域を確保し、中身をコピーして続行する | [Go 1.4][go1.4], [stack.go][stack.go] |
| 上限（既定値） | 64bit: 1GB、32bit: 250MB | [SetMaxStack][setmaxstack], [proc.go][proc.go] |
| 上限を超えたら | プログラムがクラッシュする | [SetMaxStack][setmaxstack] |

- スタックは goroutine ごとに1つあり、上限も goroutine ごと
- 上限は `debug.SetMaxStack` で変えられる。主な用途は、無限再帰したときの被害を抑えること
- クラッシュは panic ではなく fatal error なので、`recover` では止められない（下の実測で確認）

```txt
runtime: goroutine stack exceeds 1000000000-byte limit
fatal error: stack overflow
```

## 見積もり方

**1回あたりのスタックフレームのサイズ × 最大の再帰の深さ** を上限と比べる。

- フレームのサイズは、引数やローカル変数の量で変わる。概算なら100バイト程度と置く
- 正確に知りたいときは逆アセンブルして、関数の先頭でスタックポインタ（RSP）をいくつ下げているかを見る

  ```sh
  go test -c -o a.test ./step1
  go tool objdump -s sinkIsland a.test
  # MOVD.W R30, -64(RSP)  ← arm64 の例。1回で64バイト使う
  ```

### 例: 200. Number of Islands（step1 の DFS）

- 深さ 300 * 300 = 9 * 10^4、1回64バイト → 約5.8MB。1GB に対して余裕がある

## 実測

環境: Go 1.26.2 / darwin/arm64

- 上の例で全マスを陸にすると、スタックは 8MB になった
  - 必要なのは約5.8MBだが、倍々に伸びるので 4MB の次の 8MB になる
- 無限再帰させると、512MB（2^29 バイト）のスタックを使い切った時点で落ちた
  - 次に伸ばすと 1GiB（2^30 ≈ 10.7億バイト）になり、上限の10億バイトを超えるため
  - つまり既定値の 1GB に対して、**実際に使えたのは 512MB**

## 他の環境との違い

- Linux の pthread のスタックは、スレッド作成時に決めたサイズから伸びない
  - 既定値は `RLIMIT_STACK`（`ulimit -s`）で決まり、無制限なら多くの環境で 2MB（[pthread_create(3)][pthread]）
- そのため、Go では問題ない深さの再帰でも、他の言語では溢れることがある

## 出典

- [runtime/debug.SetMaxStack][setmaxstack]（公式ドキュメント）
  > The initial setting is 1 GB on 64-bit systems, 250 MB on 32-bit systems.
- [Go FAQ: Why goroutines instead of threads?][faq]（公式）
  > Go's run-time uses resizable, bounded stacks. A newly minted goroutine is given a few kilobytes
- [Go 1.4 Release Notes][go1.4]（公式）
  > the default starting size for a goroutine's stack in 1.4 has been reduced from 8192 bytes to 2048 bytes
- [Go 1.19 Release Notes][go1.19]（公式）
  > The runtime will now allocate initial goroutine stacks based on the historic average stack usage of goroutines.
- Go 1.26.2 のソースコード
  - [runtime/proc.go][proc.go]: `maxstacksize` の既定値
  - [runtime/stack.go][stack.go]: `stackMin = 2048` と、2倍に伸ばす `newstack`
- [pthread_create(3)][pthread]（Linux man-pages）

[setmaxstack]: https://pkg.go.dev/runtime/debug#SetMaxStack
[faq]: https://go.dev/doc/faq#goroutines
[go1.4]: https://go.dev/doc/go1.4#runtime
[go1.19]: https://go.dev/doc/go1.19#runtime
[proc.go]: https://github.com/golang/go/blob/go1.26.2/src/runtime/proc.go#L156-L163
[stack.go]: https://github.com/golang/go/blob/go1.26.2/src/runtime/stack.go#L1148-L1162
[pthread]: https://man7.org/linux/man-pages/man3/pthread_create.3.html
