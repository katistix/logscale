package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
)

func main() {
	filePath := flag.String("file", "logs/dummy_logs.txt", "Path to the log file")
	searchTerm := flag.String("term", "ERROR_RED_PANDA", "The string to search for")
	numWorkers := flag.Int("workers", 4, "Number of concurrent CPU cores to use")
	flag.Parse()

	// convert the search term to bytes for efficient searching
	// searchTermBytes := []byte(*searchTerm)

	fileInfo, err := os.Stat(*filePath)
	if err != nil {
		fmt.Printf("Error accessing file: %v\n", err)
		return
	}
	fileSize := fileInfo.Size()

	fmt.Printf("Target File: %s (%.2f MB)\n", *filePath, float64(fileSize)/(1024*1024))
	fmt.Printf("Using %d workers to search for '%s'...\n", *numWorkers, *searchTerm)

	chunkSize := fileSize / int64(*numWorkers)

	var wg sync.WaitGroup
	var totalCount int64 = 0

	for i := 0; i < *numWorkers; i++ {

		start := int64(i) * chunkSize
		end := start + chunkSize

		// the last worker should read until the end of the file
		if i == *numWorkers-1 {
			end = fileSize
		}

		wg.Add(1)
		go searchChunk(i, *filePath, start, end, []byte(*searchTerm), &totalCount, &wg)
	}

	// wait for all workers to finish
	wg.Wait()

	fmt.Printf("\nSearch complete! Found %d matches.", totalCount)

	// // open the file
	// file, err := os.Open(*filePath)
	// if err != nil {
	// 	fmt.Printf("Error opening file: %v\n", err)
	// 	return
	// }

	// defer file.Close()

	// // create a scanner
	// bufferedScanner := bufio.NewScanner(file)

	// // create the buffer in which the scanner will write
	// buf := make([]byte, 1024*1024)
	// // set the buffer for the scanner
	// bufferedScanner.Buffer(buf, bufio.MaxScanTokenSize)

	// foundCount := 0
	// lineNumber := 0

	// fmt.Printf("Searching for '%s' in %s...\n", searchTerm, filePath)

	// // while it can scan chunks
	// for bufferedScanner.Scan() {
	// 	// get the bytes
	// 	line := bufferedScanner.Bytes()

	// 	lineNumber++
	// 	if bytes.Contains(line, []byte(searchTerm)) {
	// 		foundCount++
	// 		fmt.Printf("(%d) match found on line: '%d'\n", foundCount, lineNumber)
	// 	}
	// }

	// if err := bufferedScanner.Err(); err != nil {
	// 	fmt.Printf("error scanning file: %v\n", err)
	// }

	// fmt.Printf("search complete! found %d matches.\n", foundCount)

}

func searchChunk(workerID int, filePath string, start int64, end int64, searchTerm []byte, totalCount *int64, wg *sync.WaitGroup) {
	defer wg.Done()

	// open the file
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("worker %d: error opening file: %v\n", workerID, err)
		return
	}
	defer file.Close()

	// seek to the start of the chunk
	_, err = file.Seek(start, 0)
	if err != nil {
		return
	}

	// define a reader with a buffer size of 1MB
	reader := bufio.NewReaderSize(file, 1024*1024)
	// define a currentOffset
	var currentOffset int64 = start

	// go to the end of the current line so we start at the beginning of the next line (unless we're at the beginning of the file)
	if workerID > 0 {
		// if we're not at the beginning, we need to discard the first line since it may be incomplete
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return
		}
		currentOffset += int64(len(line))
	}

	var localMatches int64 = 0

	// make sure we don't read past the end of our chunk
	for currentOffset < end {
		line, err := reader.ReadSlice('\n')

		// increase the current offset by the length of the line we just read
		currentOffset += int64(len(line))

		// PATTERN MATCHING
		if bytes.Contains(line, searchTerm) {
			localMatches++
			fmt.Printf("worker %d: match found at offset %d: '%s'\n", workerID, currentOffset, string(line))
		}

		if err != nil {
			break // Reached EOF or buffer error
		}

	}

	// add the local matches to the total count in a thread-safe way
	atomic.AddInt64(totalCount, localMatches)

}
