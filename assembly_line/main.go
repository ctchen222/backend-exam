package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Employee struct {
	ID    int
	Count int
}

type Item1 struct{}

type Item2 struct{}

type Item3 struct{}

type Item interface {
	// Process 這是一個耗時操作
	Process()
	Name() string
}

func (i Item1) Process()     { time.Sleep(100 * time.Millisecond) }
func (i Item1) Name() string { return "Item1" }

func (i Item2) Process()     { time.Sleep(200 * time.Millisecond) }
func (i Item2) Name() string { return "Item2" }

func (i Item3) Process()     { time.Sleep(300 * time.Millisecond) }
func (i Item3) Name() string { return "Item3" }

func main() {
	items := make([]Item, 0, 30)
	for i := 0; i < 10; i++ {
		items = append(items, Item1{}, Item2{}, Item3{})
	}
	rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })

	employees := []Employee{{ID: 1}, {ID: 2}, {ID: 3}}
	var wg sync.WaitGroup
	start := time.Now()

	for i, item := range items {
		emp := &employees[i%len(employees)]
		wg.Add(1)
		go func(emp *Employee, item Item) {
			defer wg.Done()
			fmt.Printf("員工%d 開始處理 %s\n", emp.ID, item.Name())
			item.Process()
			emp.Count++
			fmt.Printf("員工%d 結束處理 %s\n", emp.ID, item.Name())
		}(emp, item)
	}
	wg.Wait()
	fmt.Printf("---------\n總處理時間: %v\n", time.Since(start))
	for _, emp := range employees {
		fmt.Printf("員工%d 處理物品數: %d\n", emp.ID, emp.Count)
	}
}
