# gosort
# gosort: Concurrent Chunk Sorting in Go

Graded lab for the Go programming course.

**Student:** Zahra Gulamzada (251ADB023)

## What it does

The program sorts a list of integers the way large systems do it:

1. **Split** the list into chunks.
2. **Sort** every chunk at the same time, each in its own goroutine.
3. **Merge** the sorted chunks into one sorted list.

```
[5 2 9 1 7 3 8 6 4 10]
        │ split into 4 chunks
[5 2 9]  [1 7 3]  [8 6]  [4 10]
        │ sort each chunk in its own goroutine
[2 5 9]  [1 3 7]  [6 8]  [4 10]
        │ merge
[1 2 3 4 5 6 7 8 9 10]
```

## Files

| File | Description |
|------|-------------|
| `gosort.go` | My implementation (the only graded file) |
| `given.go` | `SortChunk`, which sorts a single chunk (provided) |
| `main.go` | Runs the functions and prints every step (provided) |
| `public_test.go` | Sample tests, named by grade (provided) |
| `numbers.txt` | Example input file |

## Functions in gosort.go

| Grade | Function | Purpose |
|-------|----------|---------|
| 4 | `ChunkCount(n)` | Number of chunks: ceil(sqrt(n)), at least 4 |
| 5 | `SplitChunks(nums, k)` | Splits into k chunks, order kept, sizes differ by at most 1 |
| 6 | `MergeTwo(a, b)` | Merges two sorted slices into a new sorted slice |
| 7 | `MergeAll(chunks)` | Merges any number of sorted chunks using `MergeTwo` |
| 8 | `SortChunks(chunks, sortFn)` | Sorts every chunk in its own goroutine and waits with `sync.WaitGroup` |
| 9 | `ConcurrentSort(nums)` | Full pipeline; works on a copy so `nums` is unchanged |
| 10 | `ParseNumbers(text)` | Reads one integer per line, reports errors with the line number |

## How to run

```bash
go test -race .                # run all tests with the race detector
go test -race -run TestG6 .    # run only the grade-6 tests
go run . -r 20                 # sort 20 random numbers and print every step
go run . numbers.txt           # sort the numbers in a file
gofmt -l .                     # prints nothing if formatting is correct
```

Requires Go 1.22 or newer. Only the standard library is used (`fmt`, `strconv`, `strings`, `sync`). The `sort` and `slices` packages are not imported.

## Resources and AI use

- Claude (Anthropic), used for explanations and help with the functions: <paste conversation link here>. The places where it was used are marked with comments in `gosort.go`.
- Tour of Go: https://go.dev/tour/