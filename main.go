package main

import (
	"fmt"
	"math/rand"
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
		return []int{}
	}
	var rndElements []int

	for i := 0; i < size; i++ {
		randElement := rand.Int()
		rndElements = append(rndElements, randElement)
	}

	return rndElements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {

	if len(data) == 0 {
		return 0
	}

	maxNum := 0

	for _, num := range data {
		if num > maxNum {
			maxNum = num
		}
	}

	return maxNum
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	chunkSize := len(data) / CHUNKS
	var maxChunksNums []int
	var maxNum int

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			start := i * chunkSize
			end := start + chunkSize
			if end > len(data) {
				end = len(data)
			}

			chunkMax := maximum(data[start:end])
			mu.Lock()
			maxChunksNums = append(maxChunksNums, chunkMax)
			mu.Unlock()
		}(i)
	}
	wg.Wait()

	maxNum = maximum(maxChunksNums)

	return maxNum
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
