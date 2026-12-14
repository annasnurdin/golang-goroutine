package belajar_golang_goroutine

import (
	"fmt"
	"testing"
	"time"
)

func TestRaceCondition(t *testing.T) {
	x := 0
	for i := 1; i < 1000; i++ { // bikin 1000 go routine
		go func() {
			for j := 1; j < 100; j++ {
				x = x + 1 // x di sharing di setiap go routine
			}
		}()
	}
	time.Sleep(5 * time.Second)
	fmt.Println("Counter = ", x) // hasilnya selalu beda beda karena kena race condition
}
