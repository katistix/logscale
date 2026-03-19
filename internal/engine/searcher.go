package engine

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"sync"
)

type Match struct {
	WorkerID int
	Offset   int64
	Line     []byte
}

// SearchFile orchestrates the concurrent search and returns a channel of matches.
func SearchFile(filePath string, searchTerm []byte, numWorkers int) (<-chan Match, error) {

	// get file info to determine size
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}
	fileSize := fileInfo.Size()
	chunkSize := fileSize / int64(numWorkers)

	// buffered channel to hold matches
	matches := make(chan Match, 1000)

	// we have a wait group to wait for all concurrent workers to finish
	var wg sync.WaitGroup

	// start workers
	for i := 0; i < numWorkers; i++ {

		// compute the start and end byte offsets for this worker
		start := int64(i) * chunkSize
		end := start + chunkSize

		// the last worker should read until the end of the file
		if i == numWorkers-1 {
			end = fileSize
		}

		wg.Add(1) // increment the wait group counter
		go searchChunk(i, filePath, start, end, searchTerm, matches, &wg)
	}

	// Launch a background goroutine to close the channel when all workers finish.
	// If we don't do this, the range loop reading from the channel will deadlock!
	go func() {
		wg.Wait()
		close(matches)
	}()

	return matches, nil
}

// searchChunk is the function that each worker will run to search its assigned chunk of the file.
func searchChunk(workerID int, filePath string, start int64, end int64, searchTerm []byte, matches chan<- Match, wg *sync.WaitGroup) {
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

	// make sure we don't read past the end of our chunk
	for currentOffset < end {
		line, err := reader.ReadSlice('\n')

		// increase the current offset by the length of the line we just read
		currentOffset += int64(len(line))

		// PATTERN MATCHING
		if bytes.Contains(line, searchTerm) {

			lineCopy := make([]byte, len(line))
			copy(lineCopy, line)

			// send the match to the channel
			matches <- Match{
				WorkerID: workerID,
				Offset:   currentOffset,
				Line:     lineCopy,
			}

		}

		if err != nil {
			break // Reached EOF or buffer error
		}

	}

}
