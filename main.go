package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) ([]int, error) {

	if size < 0 {
		return nil, errors.New("Negative size for slice was provided.")
	}

	if size == 0 {
		return nil, nil
	}

	result := make([]int, 0, size)

	min := 0
	max := 999999999999
	for i := 0; i < size; i++ {
		randValue := rand.IntN(max-min) + min

		result = append(result, randValue)
	}

	return result, nil
}

// maximum returns the maximum number of elements.
func maximum(data []int) (int, error) {
	if len(data) == 0 {
		return 0, errors.New("Empty slice was given.")
	}

	if len(data) == 1 {
		return data[0], nil
	}

	maxValue := data[0]
	for _, value := range data {
		if value > maxValue {
			maxValue = value
		}
	}

	return maxValue, nil
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) (int, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex

	maxChunksValues := make([]int, 0, CHUNKS)
	chunkLength := len(data) / CHUNKS

	// Создаем буферизированный канал для того чтобы слушать ошибки из горутин
	errorsList := make(chan error, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		startIndex := i * chunkLength
		var endIndex int

		/** Для последнего чанка указываем индекс конца в слайсе равному длине всего оригинального слайса, чтобы не потерять остаток при делении слайса на чанки,
		поэтому любой остаток автоматически попадет в последний чанк и будет обработан
		*/
		if i == CHUNKS-1 {
			endIndex = len(data)
		} else {
			endIndex = startIndex + chunkLength
		}

		go func(startIndex, endIndex int) {
			defer wg.Done()

			maxValue, err := maximum(data[startIndex:endIndex])

			// Если в горутине произошла ошибка - посылаем в канал где слушаем ошибки.
			if err != nil {
				errorsList <- err
			}

			// Устанавливаем мьютекс чтобы защитить запись в слайс, для того чтобы избежать гонки. После записи снимаем лок.
			mu.Lock()
			maxChunksValues = append(maxChunksValues, maxValue)
			mu.Unlock()
		}(startIndex, endIndex)
	}
	wg.Wait()
	close(errorsList)

	// Если произошла хотя бы одна ошибка в горутине - возвращаем ошибку в main
	if err := <-errorsList; err != nil {
		return 0, err
	}

	maxValue, err := maximum(maxChunksValues)

	if err != nil {
		return 0, err
	}

	return maxValue, nil
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	randomElements, err := generateRandomElements(SIZE)

	// Вызываем панику при любой ошибке в generateRandomElements, так как дальнейший поиск максимального значения бессмысленен в случае некорректных данных в слайсе
	if err != nil {
		panic(err)
	}

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max, err := maximum(randomElements)

	if err != nil {
		panic(err)
	}

	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()

	max, err = maxChunks(randomElements)

	if err != nil {
		panic(err)
	}

	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
