package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type CheckResult struct {
	URL      string
	Status   int
	Duration time.Duration
	Error    error
}

func readURLsFromFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("Не удалось открыть файл %s: %v", filename, err)
	}
	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !strings.HasPrefix(line, "http://") && !strings.HasPrefix(line, "https://") {
			line = "https://" + line
		}
		urls = append(urls, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("Ошибка при чтении файла: %v", err)
	}

	return urls, nil
}

func checkURL(url string, timeout time.Duration, results chan<- CheckResult, wg *sync.WaitGroup) {
	defer wg.Done()

	startTime := time.Now()

	client := &http.Client{
		Timeout: timeout,
	}

	resp, err := client.Get(url)
	if err != nil {
		results <- CheckResult{
			URL:      url,
			Status:   0,
			Duration: time.Since(startTime),
			Error:    err,
		}
		return
	}
	defer resp.Body.Close()

	_, err = io.Copy(io.Discard, resp.Body)
	if err != nil {
		results <- CheckResult{
			URL:      url,
			Status:   resp.StatusCode,
			Duration: time.Since(startTime),
			Error:    err,
		}
		return
	}

	results <- CheckResult{
		URL:      url,
		Status:   resp.StatusCode,
		Duration: time.Since(startTime),
		Error:    nil,
	}
}

func printResults(results []CheckResult) {
	fmt.Println("\n  Результаты доступности сайтов  ")

	successCount := 0
	errorCount := 0

	for _, result := range results {
		if result.Error != nil {
			fmt.Printf("[ERROR] %s - %v (%v)\n", result.URL, result.Error, result.Duration.Round(time.Millisecond))
			errorCount++
		} else {
			fmt.Printf("[%d] %s (%v)\n", result.Status, result.URL, result.Duration.Round(time.Millisecond))
			if result.Status >= 200 && result.Status < 300 {
				successCount++
			} else {
				errorCount++
			}
		}
	}

	fmt.Printf("Успешно: %d | Ошибки: %d | Всего: %d\n", successCount, errorCount, len(results))
}

func main() {
	timeoutFlag := flag.Int("t", 10, "Таймаут в секундах")
	helpFlag := flag.Bool("h", false, "Показать справку")
	flag.Parse()

	if *helpFlag {
		fmt.Println("Использование: downloader [опции]")
		fmt.Println("\nОпции:")
		fmt.Println("  -t int     Таймаут в секундах (по умолчанию 10)")
		fmt.Println("  -h         Показать эту справку")
		fmt.Println("\nФайл со списком URL должен называться urls.txt")
		fmt.Println("Каждый URL должен быть на новой строке")
		return
	}

	timeout := time.Duration(*timeoutFlag) * time.Second

	fmt.Printf("Запуск загрузчика с таймаутом %v...\n", timeout)

	filename := "urls.txt"
	urls, err := readURLsFromFile(filename)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}

	if len(urls) == 0 {
		fmt.Println("Файл urls.txt пуст или не содержит валидных URL")
		return
	}

	fmt.Printf("Найдено %d URL для проверки\n", len(urls))

	var wg sync.WaitGroup
	results := make(chan CheckResult, len(urls))

	for _, url := range urls {
		wg.Add(1)
		go checkURL(url, timeout, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var allResults []CheckResult
	for result := range results {
		allResults = append(allResults, result)
	}

	printResults(allResults)
}