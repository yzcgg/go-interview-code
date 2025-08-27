package main

import (
	"fmt"
	"time"
)

func main() {
	s := make(chan struct{})
	m := make(map[int]chan int, 100)
	for i := 1; i <= 100; i++ {
		m[i] = make(chan int)
	}
	for i := 1; i <= 100; i++ {
		go func(id int) {
			for {
				num := <-m[id]
				fmt.Printf("id: %d, num: %d\n", id, num)
				s <- struct{}{}
			}
		}(i)
	}
	for i := 1; i <= 1000; i++ {
		id := i % 100
		if id == 0 {
			id = 100
		}
		// fmt.Printf("id: %d, i: %d\n", id, i)
		m[id] <- i
		<-s
	}
	time.Sleep(time.Second * 10)
}
