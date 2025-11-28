package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	var countErrors int
	file, err := os.Open("logfile.log")
	scanner := bufio.NewScanner(file)

	if err != nil {
		log.Fatal(err)
		return
	}

	for scanner.Scan() {
		var line = scanner.Text()
		if strings.Contains(line, "error") {
			countErrors++
		}
	}

	fmt.Printf("Count error lines: %d\n", countErrors)
}
