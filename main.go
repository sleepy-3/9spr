package main

import (
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		fmt.Print(errors.New("wrong size"))
		return []int{}
	}
	v := make([]int, size)
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < size; i++ {
		v[i] = rand.Int()
	}
	return v
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		fmt.Print(errors.New("slice is empty"))
		return 0
	}
	sort.Ints(data)
	return data[len(data)-1]
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if data == nil {
		fmt.Print(errors.New("slice is empty"))
		return 0
	}

	var wg sync.WaitGroup
	maxElements := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		partStart := len(data) / CHUNKS * i
		partEnd := partStart + len(data)/CHUNKS

		if i == CHUNKS-1 {
			partEnd = len(data)
		}

		go func(i int, part []int) {
			defer wg.Done()
			maxElements[i] = maximum(part)
		}(i, data[partStart:partEnd])

	}
	wg.Wait()
	return maximum(maxElements)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)

	randomElements := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	timeStart := time.Now()
	max := maximum(randomElements)
	elapsed := time.Now().Sub(timeStart).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)

	timeStart = time.Now()
	max = maxChunks(randomElements)
	elapsed = time.Now().Sub(timeStart).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
