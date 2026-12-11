package lzo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCValidatorLargeOutput(t *testing.T) {
	setupTestEnvironment(t)
	v := cValidator(t)
	dir := t.TempDir()
	input := filepath.Join(dir, "zeros")
	f, err := os.Create(input)
	if err != nil {
		t.Fatal(err)
	}
	const size = 128 * 1024 * 1024 // Exceeds the old 100 MiB output buffer.
	err = f.Truncate(size)
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	compressed := filepath.Join(dir, "zeros.lzo")
	if err := os.WriteFile(compressed, v.Compress(t, input), 0600); err != nil {
		t.Fatal(err)
	}
	output := v.Decompress(t, compressed)
	if len(output) != size {
		t.Fatalf("output size = %d, want %d", len(output), size)
	}
	for i, b := range output {
		if b != 0 {
			t.Fatalf("output[%d] = %d, want zero", i, b)
		}
	}
}
