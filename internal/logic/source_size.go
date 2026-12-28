package logic

import (
	"fmt"
	"io"
	"os"
)

const MaxSourceBytes int64 = 1 << 20

func ValidateSourceSize(content string) error {
	if int64(len(content)) > MaxSourceBytes {
		return fmt.Errorf("logic: source size %d bytes exceeds limit %d bytes", len(content), MaxSourceBytes)
	}
	return nil
}

func readSourceFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxSourceBytes+1))
	if err != nil {
		return nil, err
	}
	if err := ValidateSourceSize(string(data)); err != nil {
		return nil, err
	}
	return data, nil
}
