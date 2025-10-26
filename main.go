package main

import (
	"fmt"
	"sync"
	"time"
)

// fanOut разделяет один входной канал между несколькими рабочими горутинами
func fanOut(inputCh <-chan int, numWorkers int) {
	var wg sync.WaitGroup

	// Запускаем указанное количество рабочих горутин
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			// Каждая горутина читает из общего канала
			for value := range inputCh {
				// Имитация обработки элемента
				time.Sleep(100 * time.Millisecond)
				fmt.Printf("Воркер %d обработал значение: %d\n", workerID, value)
			}
		}(i + 1) // Передаем ID воркера
	}

	// Ждем завершения всех воркеров
	wg.Wait()
}

func main() {
	numWorkers := 3    // Количество рабочих горутин
	numItems := 10     // Количество элементов для обработки
	inputCh := make(chan int)

	// Запускаем фазу распределения (fan-out)
	go fanOut(inputCh, numWorkers)

	// Отправляем данные в канал
	for i := 1; i <= numItems; i++ {
		inputCh <- i
	}
	close(inputCh) // Важно закрыть канал после отправки всех данных

	// Даем время на завершение обработки
	time.Sleep(2 * time.Second)
}