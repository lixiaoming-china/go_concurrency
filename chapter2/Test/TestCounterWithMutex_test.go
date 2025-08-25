package test

import (
	"fmt"
	"log"
	"sync"
	"testing"
	"time"
)

func TestCounterWithMutex(t *testing.T) {
	var counter int64
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			for i := 0; i < 1000000; i++ {
				mu.Lock()
				counter++
				mu.Unlock()
			}
			wg.Done()
		}()
	}
	log.Printf("%d", counter)
}

func TestTryLock(t *testing.T) {
	var mu sync.Mutex
	go func() {
		mu.Lock()
		time.Sleep(10 * time.Second)
		mu.Unlock()
	}()

	time.Sleep(time.Second)
	if mu.TryLock() {
		fmt.Println("try lock success")
		mu.Unlock()
	} else {
		fmt.Println("try lock failed")
		panic("try lock failed")
		mu.Unlock()
	}
}
