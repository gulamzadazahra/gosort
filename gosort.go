// Zahra Gulamzada 251ADB023
// Resources used: <every AI tool, website and book you used; details in comments where you used them>

package main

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
	// TODO
	return nil
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// TODO
	return nil
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// TODO
	return nil
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// TODO
	return nil, nil
}
