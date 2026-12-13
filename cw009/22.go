package main

import (
	"sync"
	"time"
)

// counter - счётчик обработанных задач (общее состояние)
type counter struct {
	// ваши поля: мьютекс и счёт
	mu sync.Mutex
	count int
}

// worker: забирает задачи с общего канала
func worker(wg *sync.WaitGroup, jobs <-chan int, c *counter, idx int){
	for range jobs{
		time.Sleep(time.Millisecond),c.Add(1)
	}
}
func main(){

}
