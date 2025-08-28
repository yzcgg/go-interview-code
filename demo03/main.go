package main

import (
	"fmt"
	"sync"
)

// 用不超过10个goroutine不重复的打印slice中的100个元素
// 创建10个无缓冲channel和10个goroutine
// 固定10个goroutine,且顺序打印
func main() {
	var wg sync.WaitGroup
	arr := make([]int, 100)
	for i := 0; i < 100; i++ {
		arr[i] = i
	}
	m := make(map[int]chan int, 10)
	s := make(chan struct{})
	for i := 0; i < 10; i++ {
		m[i] = make(chan int)
		go func(id int) {
			wg.Add(1)
			// 这个遍历channel的写法，只有当channel被显示close才会结束循环
			for num := range m[id] {
				defer wg.Done()
				fmt.Printf("goroutine %d print %d\n", i, num)
				// 发送协程打印当前数字结束的信号
				s <- struct{}{}
			}
		}(i)
	}
	for i := 1; i <= 100; i++ {
		id := i % 10
		m[id] <- i
		<- s 
	}
	// 这是一个很奇怪的坑，必须用下标来关闭channel，而不能用for k, v := range m,原因是边遍历边删除会出问题
	// 记住这个推荐写法吧
	for k, _ := range m {
		close(m[k])
		delete(m, k)
	}
	wg.Wait()
	close(s)
	fmt.Println("end")
}

func test9() {
    var wg sync.WaitGroup
    // 创建切片
    ss := make([]int, 100)
    for i := 0; i < 100; i++ {
       ss[i] = i
    }
    // 创建channel和goroutine
    hashMap := make(map[int]chan int)
    sort := make(chan struct{})
    for i := 0; i < 10; i++ {
       hashMap[i] = make(chan int)
       wg.Add(1)
       go func(idx int) {
          defer wg.Done()
          for val := range hashMap[idx] {
             fmt.Printf("go id: %d, val: %d \n", idx, val)
             sort <- struct{}{}
          }
       }(i)
    }
    // 循环切片，对10取模，找到对应channel的key，写入值
    for _, v := range ss {
       id := v % 10
       hashMap[id] <- v
       // 有序
       <-sort
    }
    // 循环结束关闭channel,删除map的key
    for k, _ := range hashMap {
       close(hashMap[k])
       delete(hashMap, k)
    }
    wg.Wait()
    close(sort)
    fmt.Println("end")
}