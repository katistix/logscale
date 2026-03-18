package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
)

func main() {
	// 1. Define our CLI Flags
	// format: flag.Type("flag_name", default_value, "description")
	sizeMB := flag.Int("size", 1000, "Target file size in MB")
	fileName := flag.String("file", "logs/dummy_logs.txt", "Output file path")
	searchTerm := flag.String("term", "ERROR_RED_PANDA", "The string to inject")
	injectCount := flag.Int("count", 15, "Number of times to inject the search term")

	// 2. Parse the flags from the terminal
	flag.Parse()

	// 3. Ensure the output directory exists (e.g., if "logs/" doesn't exist yet)
	dir := filepath.Dir(*fileName)
	if dir != "." {
		os.MkdirAll(dir, 0755)
	}

	file, err := os.Create(*fileName)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// Convert MB to Bytes
	targetSizeBytes := int64(*sizeMB) * 1024 * 1024
	writer := bufio.NewWriter(file)

	var bytesWritten int64 = 0
	linesWritten := 0
	injectionsDone := 0 // <-- 1. Add a counter to track successful injections

	// 2. Change the estimate to 90 to space them out more evenly
	approxTotalLines := targetSizeBytes / 90
	injectInterval := int(approxTotalLines) / *injectCount
	if injectInterval == 0 {
		injectInterval = 1
	}

	fmt.Printf("Generating %s (~%d MB)...\n", *fileName, *sizeMB)
	fmt.Printf("Injecting '%s' %d times...\n", *searchTerm, *injectCount)

	for bytesWritten < targetSizeBytes {
		var line string

		// 3. Add 'injectionsDone < *injectCount' to your condition
		if linesWritten > 0 && linesWritten%injectInterval == 0 && injectionsDone < *injectCount {
			line = fmt.Sprintf("2023-10-27T10:00:00Z [FATAL] Node-42 crashed due to %s in memory address 0x00F\n", *searchTerm)
			injectionsDone++ // <-- 4. Increment the counter
		} else {
			line = fmt.Sprintf("2023-10-27T10:00:%02dZ [INFO] standard background process check %d completed successfully\n", rand.Intn(60), rand.Intn(10000))
		}

		n, _ := writer.WriteString(line)
		bytesWritten += int64(n)
		linesWritten++

		if linesWritten%500000 == 0 {
			fmt.Printf("... %d MB written\n", bytesWritten/(1024*1024))
		}
	}

	writer.Flush()
	fmt.Printf("Done! Wrote %d lines to %s\n", linesWritten, *fileName)
}
