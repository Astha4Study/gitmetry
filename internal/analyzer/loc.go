package analyzer

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// LOCResult holds the line counts for a tree of source files.
type LOCResult struct {
	// PhysicalLOC is the total number of physical lines in source files.
	PhysicalLOC int
	// BlankLines is the number of blank lines.
	BlankLines int
	// CommentLines is the number of comment-only lines.
	CommentLines int
	// CodeLines is the number of non-blank, non-comment lines. This is the
	// "eligible source LOC" metric.
	CodeLines int
	// FilesScanned is the number of source files examined.
	FilesScanned int
}

// LOCOptions controls the LOC analysis.
type LOCOptions struct {
	// Extensions selects which file extensions count as source.
	Extensions Extensions
	// ExcludedDirs lists directory names to skip (by base name).
	ExcludedDirs Exclusions
}

// DefaultLOCOptions returns options with the extension and exclusion defaults.
func DefaultLOCOptions() LOCOptions {
	return LOCOptions{
		Extensions:   NewExtensions(DefaultExtensions),
		ExcludedDirs: NewExclusions(DefaultExcludedDirs),
	}
}

// CountLOC recursively walks dir and computes LOC statistics. It uses a
// small worker pool to count files concurrently.
func CountLOC(dir string, opts LOCOptions) (*LOCResult, error) {
	result := &LOCResult{}

	fileCounts := make(chan fileCount, 128)
	files := make(chan string, 64)

	// Worker pool.
	const workers = 8
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range files {
				fileCounts <- countFile(path)
			}
		}()
	}

	// Walk the tree, sending candidate files to the pool.
	var walkErr error
	var walkWg sync.WaitGroup
	walkWg.Add(1)
	go func() {
		defer walkWg.Done()
		defer close(files)
		walkErr = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				name := d.Name()
				if name == ".git" || (path != dir && opts.ExcludedDirs.Excluded(name)) {
					return filepath.SkipDir
				}
				return nil
			}
			if !IsSourceFile(path, opts.Extensions) {
				return nil
			}
			files <- path
			return nil
		})
	}()

	// Close fileCounts once the walk and all workers are done.
	go func() {
		walkWg.Wait()
		wg.Wait()
		close(fileCounts)
	}()

	// Accumulate results.
	for fc := range fileCounts {
		result.PhysicalLOC += fc.physical
		result.BlankLines += fc.blank
		result.CommentLines += fc.comment
		result.CodeLines += fc.code
		result.FilesScanned++
	}

	if walkErr != nil {
		return result, walkErr
	}
	return result, nil
}

// fileCount carries line statistics for one file.
type fileCount struct {
	physical, blank, comment, code int
}

// countFile counts lines in a single source file. It uses a simple line
// classifier: trimmed blank lines are blank; lines whose first non-space
// token is a comment marker are comment lines; everything else is code.
// Inline trailing comments on code lines are counted as code, not comment.
func countFile(path string) fileCount {
	var c fileCount
	f, err := os.Open(path)
	if err != nil {
		// Skip unreadable files.
		return c
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	inBlock := false
	for scanner.Scan() {
		line := scanner.Text()
		c.physical++
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			c.blank++
			continue
		}
		token := firstToken(trimmed)
		if inBlock {
			c.comment++
			if strings.Contains(trimmed, "*/") {
				inBlock = false
			}
			continue
		}
		switch {
		case strings.HasPrefix(token, "//"):
			c.comment++
		case strings.HasPrefix(token, "#"):
			c.comment++
		case strings.HasPrefix(token, "*"):
			c.comment++
		case strings.HasPrefix(token, ";"):
			c.comment++
		case strings.HasPrefix(token, "/*"):
			c.comment++
			if !strings.Contains(trimmed, "*/") {
				inBlock = true
			}
		default:
			c.code++
		}
	}
	return c
}

// firstToken returns the first whitespace-separated token of a trimmed line.
func firstToken(s string) string {
	if idx := strings.IndexAny(s, " \t"); idx >= 0 {
		return s[:idx]
	}
	return s
}
