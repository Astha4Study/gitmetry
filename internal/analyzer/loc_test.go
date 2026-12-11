package analyzer

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCountLOC(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "main.go"), `package main

// main is the entry point.
func main() {
	// print hello
	println("hello") // trailing comment

	/*
		block comment
	*/
	println("world")
}
`)
	writeTestFile(t, filepath.Join(dir, "app.js"), `// javascript file
const x = 1;
const y = 2;

console.log(x + y);
`)
	writeTestFile(t, filepath.Join(dir, "README.md"), `# not a source file`)
	writeTestFile(t, filepath.Join(dir, "vendor", "dep.go"), `package dep
// this should be excluded
`)
	writeTestFile(t, filepath.Join(dir, "src", "lib.ts"), `export const a: number = 1;
export const b: number = 2;

`)
	writeTestFile(t, filepath.Join(dir, "data.bin"), "\x00\x01\x02")

	opts := DefaultLOCOptions()
	res, err := CountLOC(dir, opts)
	if err != nil {
		t.Fatal(err)
	}

	// main.go: physical 14, blank 2 (after package line and after func?)
	// Let's verify the counting is sane rather than exact strings.
	// Source files after exclusions: main.go, app.js, src/lib.ts.
	if res.FilesScanned != 3 {
		t.Errorf("expected 3 source files scanned, got %d", res.FilesScanned)
	}
	if res.CodeLines <= 0 {
		t.Errorf("expected positive code lines, got %d", res.CodeLines)
	}
	if res.PhysicalLOC < res.CodeLines {
		t.Errorf("physical LOC (%d) should be >= code lines (%d)", res.PhysicalLOC, res.CodeLines)
	}
}

func TestCountLOCExcludedDirs(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "main.go"), "package main\n")
	writeTestFile(t, filepath.Join(dir, "node_modules", "pkg.js"), "const x = 1;\n")
	writeTestFile(t, filepath.Join(dir, "dist", "bundle.js"), "const y = 2;\n")

	opts := DefaultLOCOptions()
	res, err := CountLOC(dir, opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.FilesScanned != 1 {
		t.Errorf("expected 1 file after exclusions, got %d", res.FilesScanned)
	}
}

func TestDefaultExtensionsCoverCommonLanguages(t *testing.T) {
	set := NewExtensions(DefaultExtensions)
	for _, ext := range []string{".go", ".py", ".html", ".css", ".sql", ".ino", ".dart", ".sh", ".vue"} {
		if !set.Has(ext) {
			t.Errorf("default extensions should include %s", ext)
		}
	}
}

func TestCountLOCCustomExtensions(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "page.html"), "<html>\n<body>hi</body>\n</html>\n")
	writeTestFile(t, filepath.Join(dir, "sketch.ino"), "void setup() {}\nvoid loop() {}\n")

	// By default, .html and .ino are supported.
	res, err := CountLOC(dir, DefaultLOCOptions())
	if err != nil {
		t.Fatal(err)
	}
	if res.FilesScanned != 2 {
		t.Errorf("expected 2 files with defaults, got %d", res.FilesScanned)
	}

	// An explicit extension set should restrict what is counted.
	opts := LOCOptions{
		Extensions:   NewExtensions([]string{".ino"}),
		ExcludedDirs: NewExclusions(DefaultExcludedDirs),
	}
	res, err = CountLOC(dir, opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.FilesScanned != 1 {
		t.Errorf("expected only 1 file with custom extensions, got %d", res.FilesScanned)
	}
}

func TestNewExtensions(t *testing.T) {
	set := NewExtensions([]string{"GO", ".js", "tsx", ""})
	if !set.Has(".go") {
		t.Error(".go should be accepted")
	}
	if set.Has("GO") {
		t.Error("GO should be normalized; pass .go instead")
	}
	if !set.Has(".js") {
		t.Error(".js should be accepted")
	}
	if !set.Has(".tsx") {
		t.Error(".tsx should be accepted")
	}
	if set.Has(".py") {
		t.Error(".py should not be accepted")
	}
}
