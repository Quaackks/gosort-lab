// Ahmet Yagiz Bulduk 250AHC113
// Resources used: ChatGPT (OpenAI); conversation link: https://chatgpt.com/share/6b1ed7a8-b478-83eb-9842-e56fb7f87456
// Prompt: "Help me complete this Go assignment step by step,
// explain each function, help writing the code, and test the results."
// AI usage: Helped implement and test all seven functions.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "AhmetYagiz"
	StudentSurname = "Bulduk"
	StudentID      = "250AHC113"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	k := int(math.Ceil(math.Sqrt(float64(n))))

	if k < 4 {
		return 4
	}

	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)

	baseSize := len(nums) / k
	extra := len(nums) % k

	start := 0

	for i := 0; i < k; i++ {
		size := baseSize

		if i < extra {
			size++
		}

		end := start + size
		chunks[i] = nums[start:end]
		start = end
	}

	return chunks
}

func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))

	i := 0
	j := 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	for i < len(a) {
		result = append(result, a[i])
		i++
	}

	for j < len(b) {
		result = append(result, b[j])
		j++
	}

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	result := []int{}

	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
	}

	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	numbers := []int{}
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		num, err := strconv.Atoi(line)

		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		numbers = append(numbers, num)
	}

	return numbers, nil
}
