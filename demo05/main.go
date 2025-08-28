package main

import (
	"fmt"
	"sync"
)

// 只用1个chan实现0，1交替打印
// 2个goroutine谁先执行是不一定的
func main() {
	ch := make(chan struct{})
	var wg sync.WaitGroup
	// 先在外面添加2个goroutine
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 2; i++ {
			<-ch
			fmt.Println("g1 print 0")
			ch <- struct{}{}
		}
		
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 2; i++ {
			<-ch
			fmt.Println("g2 print 1")
			ch <- struct{}{}
		}
		<-ch
	}()
	ch <- struct{}{}
	wg.Wait()
	close(ch)
	fmt.Println("end")
}
