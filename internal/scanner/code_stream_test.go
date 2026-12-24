package scanner

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/HarshalPatel1972/spectra/internal/detector"
)

func rsaPatterns() []detector.PatternEntry {
	return []detector.PatternEntry{{
		Algorithm: "RSA",
		Patterns:  []*regexp.Regexp{regexp.MustCompile(`GenerateKey\(`)},
	}}
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sample.go")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestScanFileLinesFindsKeySizeAfterAndBeforeMatch(t *testing.T) {
	content := strings.Join([]string{
		"package main",           // 1
		"",                       // 2
		"key, _ := GenerateKey(", // 3: match
		"  rand.Reader,",         // 4
		"  // padding",           // 5
		"  2048)",                // 6: three lines after
		"x := 1",                 // 7
		"bits := 4096",           // 8: three lines before 11
		"y := 2",                 // 9
		"z := 3",                 // 10
		"k2, _ := GenerateKey(",  // 11: match
	}, "\n")
	findings, err := scanFileLines(writeTemp(t, content), "sample.go", "go", rsaPatterns())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2", len(findings))
	}
	if findings[0].LineNumber != 3 || findings[0].KeySize != 2048 {
		t.Errorf("first finding: line %d key %d, want line 3 key 2048", findings[0].LineNumber, findings[0].KeySize)
	}
	if findings[1].LineNumber != 11 || findings[1].KeySize != 4096 {
		t.Errorf("second finding: line %d key %d, want line 11 key 4096", findings[1].LineNumber, findings[1].KeySize)
	}
}

func TestScanFileLinesKeepsScanningPastVeryLongLine(t *testing.T) {
	long := strings.Repeat("a", maxLineBytes+500)
	content := long + "\nGenerateKey(rand.Reader, 3072)\n"
	findings, err := scanFileLines(writeTemp(t, content), "bundle.js", "javascript", rsaPatterns())
	if err != nil {
		t.Fatalf("scan failed on a long line: %v", err)
	}
	if len(findings) != 1 || findings[0].LineNumber != 2 || findings[0].KeySize != 3072 {
		t.Fatalf("got %+v, want one finding on line 2 with key size 3072", findings)
	}
}

func TestScanFileLinesCollapsesConsecutiveMatches(t *testing.T) {
	content := "GenerateKey(a)\nGenerateKey(b)\n\nGenerateKey(c)"
	findings, err := scanFileLines(writeTemp(t, content), "sample.go", "go", rsaPatterns())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 2 || findings[0].OccurrenceCount != 2 || findings[1].LineNumber != 4 {
		t.Fatalf("got %+v, want 2 findings (first seen twice, second on line 4)", findings)
	}
}

func TestReadCappedLine(t *testing.T) {
	r := bufio.NewReaderSize(strings.NewReader("one\r\n"+strings.Repeat("b", 40)+"\nlast"), 16)
	var got []string
	for {
		line, err := readCappedLine(r, 10)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, string(line))
	}
	want := []string{"one", strings.Repeat("b", 10), "last"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", got, want)
	}
}
