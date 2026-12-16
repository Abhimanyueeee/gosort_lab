// Abhimanyujalan Kaladevi-Shaju 241ADB125
// Resources used: Claude (Anthropic AI assistant) helped me write and explain the functions in this file; Tour of Go (go.dev/tour) for goroutines and slices; Go standard library docs for strconv, strings and sync.WaitGroup
// chatlink: https://claude.ai/share/719d26d5-33e5-47f4-9b3b-d08cf934243b
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Abhimanyujalan"
	StudentSurname = "Kaladevi-Shaju"
	StudentID      = "241ADB125"
)

// ChunkCount returns ceil(sqrt(n)), but never less than 4.
func ChunkCount(n int) int {
	k := int(math.Sqrt(float64(n)))
	// fix possible float rounding so that k is exactly ceil(sqrt(n))
	for k*k < n {
		k++
	}
	for k > 0 && (k-1)*(k-1) >= n {
		k--
	}
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the order.
// Sizes differ by at most 1 and the bigger chunks come first.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		// the third index limits the capacity so append can't touch the next chunk
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into a new sorted slice.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.
// It merges them in pairs, round by round, which is faster than
// merging everything into one growing slice.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	current := chunks
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i])
			}
		}
		current = next
	}
	// return a copy so the result never shares memory with an input chunk
	return MergeTwo(current[0], nil)
}

// SortChunks sorts every chunk in its own goroutine and waits for all of them.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // before starting the goroutine
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort splits, sorts the chunks concurrently and merges them.
// nums itself is not changed.
func ConcurrentSort(nums []int) []int {
	// copy first, because the chunks share memory with the slice they come from
	cp := make([]int, len(nums))
	copy(cp, nums)

	k := ChunkCount(len(cp))
	chunks := SplitChunks(cp, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line. Blank lines are skipped.
// On the first bad line it returns an error with "line N".
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
