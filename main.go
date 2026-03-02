package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	start := time.Now()
	urls := []string{
		"https://gobyexample.com/",
		"https://youtube.com/",
		"http://google.com",
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var working []string
	var broken []string

	for _, url := range urls {

		wg.Add(1)

		go func(u string) {
			defer wg.Done()

			fmt.Printf("Checking: %s...\n", u)

			resp, err := http.Get(u)

			mu.Lock()
			if err != nil {
				fmt.Printf("Error checking %s: %v\n", u, err)
				broken = append(broken, u)
			} else {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					working = append(working, u)
				} else {
					broken = append(broken, u)
				}
				fmt.Printf("Finished %s with code: %d\n", u, resp.StatusCode)
			}
			mu.Unlock()
		}(url)
	}

	wg.Wait()

	fmt.Printf("\n--- Results ---\n")
	fmt.Printf("%d Working\n%d Not working\n", len(working), len(broken))
	fmt.Printf("Program completed in %v.\n", time.Since(start))
}
