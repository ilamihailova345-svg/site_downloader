package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

// 1. Чтение файла

// открывает файл, читает его построчно и возвращает срез строк
func readURLs(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var urls []string
	// для построчного чтения файла
	scanner := bufio.NewScanner(file)
	
	// цикл сканирует файл до конца
	for scanner.Scan() {
		url := scanner.Text() // получаем текущую строку
		if url != "" {        // игнорируем пустые строки
			urls = append(urls, url) // добавляем ссылку в список
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return urls, nil
}

// 2. Проверка ссылки

// выполняет HTTP GET-запрос и печатает статус-код
func checkURL(url string, client *http.Client, wg *sync.WaitGroup) {
	defer wg.Done()

	start := time.Now() // засекаем время

	// GET-запрос с использованием клиента
	resp, err := client.Get(url)
	if err != nil {
		duration := time.Since(start)
		fmt.Printf("[ERROR] %s (%v)\n", url, duration)
		return
	}
	// закрываем тело ответа после чтения
	defer resp.Body.Close()

	duration := time.Since(start) // считаем время
	
	fmt.Printf("[%d] %s (%v)\n", resp.StatusCode, url, duration)
}

// 3. Главная функция 

func main() {
	// читаем ссылки
	urls, err := readURLs("urls.txt")
	if err != nil {
		fmt.Printf("Ошибка чтения файла: %v\n", err)
		os.Exit(1)
	}

	// если файл оказался пустым
	if len(urls) == 0 {
		fmt.Println("Файл urls.txt пуст.")
		os.Exit(0)
	}

	fmt.Printf("Начинаем проверку %d ссылок...\n\n", len(urls))

	// HTTP-клиент, задаем таймаут 5 секунд,чтобы программа не зависла
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	var wg sync.WaitGroup // для ожидания горутин

	// запускаем горутину для ссылки
	for _, url := range urls {
		wg.Add(1) 
	
		go checkURL(url, client, &wg)
	}

	wg.Wait()
	
	fmt.Println("\nПроверка завершена.")
}