package main

import (
	"fmt"
	"sync"
)

// 2 个协程交替打印奇数偶数
func main() {
	var wg sync.WaitGroup
	ch1 := make(chan int)
	ch2 := make(chan int)
	go func() {
		defer wg.Done()
		wg.Add(1)
		for i := 0; i < 100; i++ {
			num := <-ch1
			fmt.Println("g1 print ", num)
			ch2 <- num + 1
		}
		<- ch1
	}()
	go func() {
		defer wg.Done()
		wg.Add(1)
		for i := 0; i < 100; i++ {
			num := <-ch2
			fmt.Println("g2 print ", num)
			ch1 <- num + 1
		}
	}()
	ch1 <- 1
	wg.Wait()
	close(ch1)
	close(ch2)
	fmt.Println("end")
}
