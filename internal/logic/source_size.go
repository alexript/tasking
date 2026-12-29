package logic

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"syscall"
	"time"
)

const MaxSourceBytes int64 = 1 << 20

const windowsErrorSharingViolation syscall.Errno = 32

func ValidateSourceSize(content string) error {
	if int64(len(content)) > MaxSourceBytes {
		return fmt.Errorf("logic: source size %d bytes exceeds limit %d bytes", len(content), MaxSourceBytes)
	}
	return nil
}

func readSourceFile(path string) ([]byte, error) {
	file, err := openSourceFile(path)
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

func openSourceFile(path string) (*os.File, error) {
	delay := 10 * time.Millisecond
	var file *os.File
	var err error
	for attempt := 0; attempt < 6; attempt++ {
		file, err = os.Open(path)
		if err == nil || !retryableSourceOpenError(err) {
			return file, err
		}
		if attempt < 5 {
			time.Sleep(delay)
			delay *= 2
		}
	}
	return file, err
}

func retryableSourceOpenError(err error) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	return os.IsPermission(err) || errors.Is(err, windowsErrorSharingViolation)
}
