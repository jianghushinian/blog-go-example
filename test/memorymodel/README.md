# test/memorymodel

本文示例对应博客文章：[Go 内存模型详解：happens-before 到底保证了什么](https://jianghushinian.cn/2026/12/10/go-memory-model/)

在 `test/memorymodel` 目录下逐个运行：

```bash
go run -race ./reorder
go run -race ./reorder/fixed
go run -race ./doneflag
go run -race ./doublecheck
go run -race ./sleep
go run -race ./goroutineexit
go run -race ./channel
go run -race ./unbuffered
go run -race ./buffered
go run -race ./mutex
go run -race ./once
go run -race ./atomic
go run -race ./syncmap
```

| 目录 | 说明 |
| --- | --- |
| `reorder` | 没有同步时，可能看到 `b = 2` 却看不到 `a = 1` |
| `reorder/fixed` | 用 channel 建立 happens-before 后，稳定输出 `2 1` |
| `doneflag` | 忙等标志位，既可能看不到写，也可能永远等不到 |
| `doublecheck` | 双重检查锁定，看到 `done` 不代表看到 `a` |
| `sleep` | `time.Sleep` 不建立 happens-before |
| `goroutineexit` | goroutine 退出不建立 happens-before |
| `channel` | channel 发送/接收建立 happens-before |
| `unbuffered` | 无缓冲 channel 的接收 happens-before 发送完成 |
| `buffered` | 用带缓冲 channel 当计数信号量 |
| `mutex` | Unlock happens-before 后续 Lock 返回 |
| `once` | `once.Do` 的完成 happens-before 所有返回 |
| `atomic` | 原子操作建立顺序一致 |
| `syncmap` | Load + Store 没有 data race，但存在逻辑竞态 |

`reorder`、`doneflag`、`doublecheck`、`sleep`、`goroutineexit` 是故意保留数据竞争的示例，运行时会打印 `WARNING: DATA RACE`，部分示例的输出会随调度变化。

`syncmap` 不会报 data race，但两个 goroutine 会同时判断 key 不存在，然后各自写入，运行结果通常是 `stores: 2`；它用来区分 data race 和逻辑竞态。
