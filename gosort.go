// Zahra Gulamzada 251ADB023
// Resources used: <every AI tool, website and book you used; details in comments where you used them>

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Zahra"
	StudentSurname = "Gulamzada"
	StudentID      = "251ADB023"
)

func ChunkCount(n int) int {
	// AI (Claude): prompt "how do I compute ceil(sqrt(n)) in Go".
	//   I used the idea of an integer loop to avoid floating-point rounding.
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		return 4
	}
	return k
}

func SplitChunks(nums []int, k int) [][]int {
	base := len(nums) / k  // every chunk has at least this many elements
	extra := len(nums) % k // the first extra chunks get one more
	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		chunks[i] = nums[start : start+size]
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// AI (Claude): prompt "help me write MergeTwo in Go, merging two sorted
	//   slices with two indexes, without importing sort or slices"
	//   I used the two-index merge idea and the "append the leftovers" step.
	result := make([]int, 0, len(a)+len(b)) // new slice, so a and b are never changed
	i, j := 0, 0                            // i walks through a, j walks through b

	// Take the smaller front element until one slice runs out.
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	// At most one of these still has elements; they are already sorted,
	// so they can be appended as they are.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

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
	// AI (Claude): prompt "<i need help with this i kind remember how its done but i cant put it in to code. I know it parts the array in specific intervals and sorts it and repeats it until the whole thing is sort>"
	//   I used the WaitGroup pattern (Add before go, Done in defer, Wait after the loop).
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // one more goroutine to wait for, before starting it
		go func(c []int) {
			defer wg.Done() // this goroutine is finished
			sortFn(c)
		}(chunk)
	}
	wg.Wait() // block until every Done() has happened
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunk and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	//1. sub slices share memory so sorting them would change nums
	cp := make([]int, len(nums))
	copy(cp, nums)
	chunks := SplitChunks(cp, ChunkCount(len(cp)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// AI (Claude): prompt "<plss help me with thisss >"
	//   I used the plan: Split into lines, TrimSpace, skip blanks, Atoi, and
	//   an error that contains the line number.
	lines := strings.Split(text, "\n")
	nums := make([]int, 0, len(lines))
	for i, line := range lines {
		line = strings.TrimSpace(line) // removes spaces, tabs and \r
		if line == "" {
			continue // blank lines are skipped, but still counted by i
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
