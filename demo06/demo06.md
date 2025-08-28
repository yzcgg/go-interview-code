# 用context进行超时控制

## 1. `ctx.Done()` 返回什么？

* `ctx.Done()` **返回一个只读 channel** (`<-chan struct{}`)。
* 这个 channel 的特点：

  1. **正常情况下**：一直阻塞，永远收不到值。
  2. **在以下情况触发时**：这个 channel 会被 `close`，所有监听它的 goroutine 都会立刻解除阻塞：

     * 超时到了 (`context.WithTimeout`)
     * 调用了取消函数 (`cancel()`)
     * 父 context 被取消

⚡注意：`ctx.Done()` 这个 channel **不会传值**，只是会被关闭，goroutine 用 `<-ctx.Done()` 检测是否结束。

---

## 2. `cancel` 的作用是什么？

* `cancel` 是一个 **函数**，它的作用是：

  * 手动关闭 `ctx.Done()` 这个 channel（提前触发取消信号）。
  * 释放内部资源（比如计时器）。

比如你创建一个超时 Context：

```go
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
```

这个时候有两种方式会触发 `ctx.Done()`：

1. 1 秒到了（超时自动取消）。
2. 手动调用 `cancel()`。

---

## 3. `cancel` 应该在什么时机执行？

Go 官方推荐写法：

```go
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()
```

原因：

* 就算你依赖超时触发，**也应该在函数退出前调用 `cancel()`**，以释放资源（避免 goroutine 泄漏和计时器占用）。
* 所以最佳实践：**谁创建 ctx，谁负责 cancel**。

---

## ✅ 总结

* `ctx.Done()` → 返回一个只读 channel，用来感知取消/超时。**channel 被关闭时，表示 ctx 已失效**。
* `cancel` → 手动触发取消，同时释放内部资源。
* **时机** → 谁创建 ctx，谁负责在函数结束前 `cancel()`，即使你只依赖超时也要写 `defer cancel()`。
