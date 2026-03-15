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

func init() {
	rand.Seed(time.Now().UnixNano())
}
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rand.Int() + 1
	}
	return data
}

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	maxVal := data[0]
	for _, v := range data {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkMax := make([]int, CHUNKS)
	for i := range chunkMax {
		chunkMax[i] = -1
	}

	chunkSize := len(data) / CHUNKS
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := (i + 1) * chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}
		if start >= len(data) {
			continue
		}
		wg.Add(1)
		go func(part []int, idx int) {
			defer wg.Done()
			if len(part) == 0 {
				return
			}
			maxVal := part[0]
			for _, v := range part {
				if v > maxVal {
					maxVal = v
				}
			}
			chunkMax[idx] = maxVal
		}(data[start:end], i)
	}

	wg.Wait()

	result := 0
	for _, v := range chunkMax {
		if v > result {
			result = v
		}
	}
	return result
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max1 := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max1, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max2 := maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max2, elapsed)
}
