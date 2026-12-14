package belajar_golang_goroutine

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestMutex(t *testing.T) {
	x := 0
	var mutex sync.Mutex

	for i := 1; i <= 1000; i++ { // bikin 1000 go routine
		go func() {
			for j := 1; j <= 100; j++ {
				mutex.Lock()
				x = x + 1 // x di sharing di setiap go routine
				mutex.Unlock()
			}
		}()
	}
	time.Sleep(5 * time.Second)
	fmt.Println("Counter = ", x) // hasilnya selalu beda beda karena kena race condition
}
