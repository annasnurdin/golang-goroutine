package belajar_golang_goroutine

import (
	"context"
	"fmt"
	"testing"
)

func TestContext(t *testing.T) {
	background := context.Background()
	fmt.Println(background)

	todo := context.TODO()
	fmt.Println(todo)
}

func TestContextWithValue(t *testing.T) {
	contextA := context.Background()

	contextB := context.WithValue(contextA, "b", "Bbesar")
	contextC := context.WithValue(contextA, "c", "Cbesar")

	contextD := context.WithValue(contextB, "d", "Dbesar")
	contextE := context.WithValue(contextB, "e", "Ebesar")

	contextF := context.WithValue(contextC, "f", "Fbesar")

	fmt.Println(contextA)
	fmt.Println(contextB)
	fmt.Println(contextC)
	fmt.Println(contextD)
	fmt.Println(contextE)
	fmt.Println(contextF)

	fmt.Println(contextF.Value("c")) // ambil value context, nanya ke diri sendiri dulu, apakah ada? kalau tidak ada, ambil ke parentnya
	// context tidak bisa ambil ke childnya
}
