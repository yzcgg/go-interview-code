package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// 创建 1000 个协程，并且进行打印
// 总共超时时间 1s，1s 没执行完就超时
func main() {
	var wg sync.WaitGroup

	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond * 1)
	// 这里手动调用cancel只是一个规范写法。
	// 实际上超时时间到了ctx.Done()就收到值，那时cancel会被触发
	defer cancel()

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			select {
				case <-ctx.Done():
					fmt.Println("goroutine", id, "timeout")
					return
				default:
					fmt.Println("goroutine", id, "print", id)
			}
		}(i)
	}

	<-ctx.Done()
	fmt.Println("exec done")
	wg.Wait()
	fmt.Println("end")
}
