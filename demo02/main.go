package main

import (
	"fmt"
	"sync"
)

// 3个goroutine交替打印abc3次
// 思路1: 收到信号就开始。
func main() {
	ch1 := make(chan struct{})
	ch2 := make(chan struct{})
	ch3 := make(chan struct{})
	var wg sync.WaitGroup
	go func(x int) {
		defer func() {
			wg.Done()
		}()
		wg.Add(1)
		for i := 0; i < x; i++ {
			<-ch1
			fmt.Println("goroutine1 print a")
			ch2 <- struct{}{}
		}
		// 最后的时候，goroutine1读出goroutine3写入的
		<-ch1
	}(3)
	go func(x int) {
		defer func() {
			wg.Done()
		}()
		wg.Add(1)
		for i := 0; i < x; i++ {
			<-ch2
			fmt.Println("goroutine1 print b")
			ch3 <- struct{}{}
		}
	}(3)
	go func(x int) {
		defer func() {
			wg.Done()
		}()
		wg.Add(1)
		for i := 0; i < x; i++ {
			<-ch3
			fmt.Println("goroutine3 print c")
			ch1 <- struct{}{} // 最后的时候，goroutine3会阻塞在这里，因为写入了无缓冲区的ch1
		}
	}(3)
	ch1 <- struct{}{}
	wg.Wait()
	close(ch1)
	close(ch2)
	close(ch3)
	fmt.Println("end")
}
