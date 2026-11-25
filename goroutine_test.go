package belajar_golang_goroutine

import (
	"fmt"
	"testing"
)

func RunHelloWorld() {
	fmt.Println("Hello world")
}

func TestCreateGoroutine(t *testing.T) {
	go RunHelloWorld() // running secara acynchronous, tidak ditunggu sampai selesai
	fmt.Println("Aw")
}
