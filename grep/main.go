package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

const (
	RESET = "\033[0m"
	GREEN = "\033[32m"
	PINK  = "\033[35m"
	RED   = "\033[31m"
)

func isBinary(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}

	defer file.Close()
	buf := make([]byte, 16)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return false
	}
	return bytes.Contains(buf[:n], []byte{0})
}

type FileTask struct {
	path string
}

type Result struct {
	path    string
	line    string
	isBinary bool
	err     error
}

func searchInFile(path, pattern string) Result {
	if isBinary(path) {
		return Result{path: path, isBinary: true}
	}

	f, err := os.Open(path)
	if err != nil {
		return Result{path: path, err: err}
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, pattern) {
			return Result{path: path, line: line}
		}
	}

	if err := scanner.Err(); err != nil {
		return Result{path: path, err: err}
	}

	return Result{path: path}
}

func worker(tasks <-chan FileTask, results chan<- Result, pattern string, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		result := searchInFile(task.path, pattern)
		if result.line != "" || result.isBinary || result.err != nil {
			results <- result
		}
	}
}

func main() {
	if len(os.Args) < 3 {
		fmt.Printf("grep: expect 3 arguments but passed, %d\n", len(os.Args)-1)
		return
	}

	pattern, basedir := os.Args[1], os.Args[2]

	numWorkers := runtime.NumCPU()
	tasks := make(chan FileTask, 100)
	results := make(chan Result, 100)

	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(tasks, results, pattern, &wg)
	}

	go func() {
		defer close(tasks)
		filepath.Walk(basedir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if !info.IsDir() {
				tasks <- FileTask{path: path}
			}
			return nil
		})
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		if result.err != nil {
			fmt.Printf("grep: Occurred an error during processing file %s\n", result.path)
		} else if result.isBinary {
			fmt.Printf("grep: %s: binary file matches\n", result.path)
		} else if result.line != "" {
			fmt.Printf("%s%s%s:%s%s\n", PINK, result.path, GREEN, RESET, result.line)
		}
	}
}
