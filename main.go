package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	args := os.Args
	if len(args) < 4 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(args) > 4 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	rawBaseURL := args[1]
	maxConcurrency, err := strconv.Atoi(args[2])
	if err != nil {
		fmt.Println("Invalid Integer: ", err)
		return
	}
	maxPages, err := strconv.Atoi(args[3])
	if err != nil {
		fmt.Println("Invalid Integer: ", err)
		return
	}
	cfg, err := configure(rawBaseURL, maxPages, maxConcurrency)
	if err != nil {
		fmt.Printf("Error - configure: %v", err)
		return
	}
	fmt.Printf("starting crawl of: %v\n", args[1])
	cfg.wg.Add(1)
	go cfg.crawlPage(rawBaseURL)
	cfg.wg.Wait()
	err = writeJSONReport(cfg.pages, "report.json")
	if err != nil {
		fmt.Printf("There was an error in generating the JSON report fo the web crawl: %v \n", err)
	}
	/*
		for normalizedURL := range cfg.pages {
			fmt.Printf("found: %s\n", normalizedURL)
		}
	*/
}
