package main

import "testing"

// Пишите тесты в этом файле

// TestGenerateRandomElements проверяет генерацию слайса
func TestGenerateRandomElements(t *testing.T) {
	// Проверяем, что при размере 0 возвращается пустой слайс
	data := generateRandomElements(0)

	// Проверяем длину пустого слайса
	if len(data) != 0 {
		t.Fatalf("ожидалась длина 0, получена %d", len(data))
	}

	// Проверяем, что при отрицательном размере возвращается пустой слайс
	data = generateRandomElements(-5)

	// Проверяем длину пустого слайса
	if len(data) != 0 {
		t.Fatalf("ожидалась длина 0, получена %d", len(data))
	}

	// Генерируем слайс из 10 элементов
	data = generateRandomElements(10)

	// Проверяем длину сгенерированного слайса
	if len(data) != 10 {
		t.Fatalf("ожидалась длина 10, получена %d", len(data))
	}

	// Проверяем, что все числа положительные
	for _, value := range data {
		if value <= 0 {
			t.Fatalf("ожидалось положительное число, получено %d", value)
		}
	}
}

// TestMaximum проверяет поиск максимального значения
func TestMaximum(t *testing.T) {
	// Описываем набор тестовых случаев
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		// Проверяем пустой слайс
		{name: "empty slice", data: []int{}, expected: 0},

		// Проверяем слайс из одного элемента
		{name: "single element", data: []int{7}, expected: 7},

		// Проверяем обычный слайс
		{name: "several elements", data: []int{1, 5, 3, 9, 2}, expected: 9},

		// Проверяем слайс с одинаковыми элементами
		{name: "equal elements", data: []int{4, 4, 4}, expected: 4},

		// Проверяем максимум в начале слайса
		{name: "maximum first", data: []int{10, 1, 2, 3}, expected: 10},

		// Проверяем максимум в конце слайса
		{name: "maximum last", data: []int{1, 2, 3, 10}, expected: 10},
	}

	// Запускаем все тесты
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Получаем результат функции maximum
			result := maximum(test.data)

			// Сравниваем результат с ожидаемым значением
			if result != test.expected {
				t.Fatalf("ожидалось %d, получено %d", test.expected, result)
			}
		})
	}
}

// TestMaxChunks проверяет многопоточный поиск максимума
func TestMaxChunks(t *testing.T) {
	// Описываем набор тестовых случаев
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		// Проверяем пустой слайс
		{name: "empty slice", data: []int{}, expected: 0},

		// Проверяем слайс из одного элемента
		{name: "single element", data: []int{5}, expected: 5},

		// Проверяем слайс, где элементов меньше CHUNKS
		{name: "less than chunks", data: []int{1, 9, 3}, expected: 9},

		// Проверяем обычный слайс
		{name: "several elements", data: []int{1, 5, 3, 9, 2, 11, 4, 8}, expected: 11},

		// Проверяем слайс, длина которого не делится ровно на CHUNKS
		{name: "not evenly divisible", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 99, 10}, expected: 99},
	}

	// Запускаем все тесты
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Получаем результат функции maxChunks
			result := maxChunks(test.data)

			// Сравниваем результат с ожидаемым значением
			if result != test.expected {
				t.Fatalf("ожидалось %d, получено %d", test.expected, result)
			}
		})
	}
}
