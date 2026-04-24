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
	// ваш код здесь
	// Если размер меньше или равен нулю, возвращаем пустой слайс
	if size <= 0 {
		return []int{}
	}
	// Создаём слайс нужного размера
	data := make([]int, size)
	// Заполняем слайс случайными положительными числами
	for i := range data {
		data[i] = rand.Intn(size) + 1
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	// Если слайс пустой, возвращаем 0
	if len(data) == 0 {
		return 0
	}
	maxValue := data[0]

	for _, value := range data {

		if value > maxValue {
			maxValue = value
		}
	}

	// Возвращаем найденный максимум
	return maxValue
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	// Если слайс пустой, возвращаем 0
	if len(data) == 0 {
		return 0
	}

	// Определяем количество частей для обработки
	chunksCount := CHUNKS

	// Если элементов меньше, чем частей, уменьшаем количество частей
	if len(data) < chunksCount {
		chunksCount = len(data)
	}
	// Создаём слайс для максимумов из каждой части
	maxValues := make([]int, chunksCount)

	// Создаём WaitGroup для ожидания завершения всех горутин
	var wg sync.WaitGroup

	// Вычисляем базовый размер одной части
	chunkSize := len(data) / chunksCount

	// Запускаем горутины в цикле
	for i := 0; i < chunksCount; i++ {
		// Увеличиваем счётчик WaitGroup
		wg.Add(1)

		// Вычисляем начальный индекс части
		start := i * chunkSize

		// Вычисляем конечный индекс части
		end := start + chunkSize

		// Для последней части берём все оставшиеся элементы
		if i == chunksCount-1 {
			end = len(data)
		}

		// Запускаем горутину для поиска максимума в отдельной части
		go func(index int, chunk []int) {
			// Сообщаем WaitGroup, что горутина завершилась
			defer wg.Done()

			// Находим максимум в переданной части
			maxValues[index] = maximum(chunk)
		}(i, data[start:end])
	}

	// Ожидаем завершения всех горутин
	wg.Wait()

	// Находим максимум среди максимумов всех частей
	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
