package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	start := time.Now()
	urls := []string{
		"https://gobyexample.com/",
		"https://youtuccbe.com/",
		"https://spotify.com/",
	}

	working, broken := urlStatus(urls)

	fmt.Printf("%d Working\n%d. Not working.\n", len(working), len(broken))
	end := time.Since(start)
	fmt.Printf("Program completed in %v.\n", end)

}

func urlStatus(u []string) ([]string, []string) {

	var (
		workingURL    []string
		notWorkingURL []string
	)

	fmt.Println("Porcessing...")

	totalURL := len(u)

	for i, url := range u {
		fmt.Printf("(%1d/%d) checking... %s", i+1, totalURL, url)
		resp, err := http.Get(url)

		if err != nil {
			fmt.Printf("Error: %v\n", err)
			notWorkingURL = append(notWorkingURL, url)
			continue
		}

		defer resp.Body.Close()

		fmt.Printf("Process done with exit status code: %v.\n", resp.StatusCode)

		if resp.StatusCode == http.StatusOK {
			workingURL = append(workingURL, url)

		} else {
			notWorkingURL = append(notWorkingURL, url)
		}

	}

	fmt.Println("Done.")

	return workingURL, notWorkingURL
}
