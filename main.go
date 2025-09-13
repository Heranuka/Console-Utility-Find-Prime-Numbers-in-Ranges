package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Range struct {
	start int
	end   int
}

func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func findPrimes(ctx context.Context, r Range, primesCh chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := r.start; i <= r.end; i++ {
		select {
		case <-ctx.Done():
			return
		default:
			if isPrime(i) {
				primesCh <- i
			}
		}
	}
}

func parseRanges(ranges []string) ([]Range, error) {
	result := make([]Range, 0, len(ranges))
	for _, r := range ranges {
		parts := strings.Split(r, ":")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid range format: %s", r)
		}
		start, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("invalid start in range %s: %v", r, err)
		}
		end, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, fmt.Errorf("invalid end in range %s: %v", r, err)
		}
		if start > end {
			return nil, fmt.Errorf("start is greater than end in range %s", r)
		}
		result = append(result, Range{start: start, end: end})
	}
	return result, nil
}

func main() {
	fileName := flag.String("file", "primes.txt", "Output file name to write primes")
	timeoutSec := flag.Int("timeout", 10, "Timeout in seconds")
	rangeFlags := flag.String("range", "", "Comma-separated numeric ranges e.g. 1:10,200:300")
	flag.Parse()

	if *rangeFlags == "" {
		fmt.Println("Please provide at least one --range argument")
		os.Exit(1)
	}

	rangesStr := strings.Split(*rangeFlags, ",")
	ranges, err := parseRanges(rangesStr)
	if err != nil {
		fmt.Printf("Error parsing ranges: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(*timeoutSec)*time.Second)
	defer cancel()

	primesCh := make(chan int, 100)
	var wg sync.WaitGroup

	for _, r := range ranges {
		wg.Add(1)
		go findPrimes(ctx, r, primesCh, &wg)
	}

	go func() {
		wg.Wait()
		close(primesCh)
	}()

	file, err := os.Create(*fileName)
	if err != nil {
		fmt.Printf("Failed to create file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case p, ok := <-primesCh:
				if !ok {
					return
				}
				fmt.Fprintln(writer, p)
			case <-ctx.Done():
				return
			}
		}
	}()

	select {
	case <-done:
	case <-ctx.Done():
		fmt.Println("Timeout reached, stopping execution...")
	}

	writer.Flush()
	fmt.Printf("Prime numbers written to: %s\n", *fileName)
}
