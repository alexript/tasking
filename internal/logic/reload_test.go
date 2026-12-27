package logic

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestReloaderConcurrentReloadsAndEvaluations(t *testing.T) {
	project := t.TempDir()
	path := filepath.Join(project, "value.lisp")
	if err := writeLispAtomic(path, "(defn value [] 0)\n"); err != nil {
		t.Fatal(err)
	}
	reloader := NewReloader(SourcesOptions{ProjectDir: project})

	var wait sync.WaitGroup
	errors := make(chan error, 8)
	wait.Add(5)
	go func() {
		defer wait.Done()
		for index := 1; index <= 10; index++ {
			content := fmt.Sprintf("(defn value [] %d)\n", index%2+1)
			if err := writeLispAtomic(path, content); err != nil {
				errors <- err
				return
			}
		}
	}()
	for range 2 {
		go func() {
			defer wait.Done()
			for range 10 {
				if !reloader.Reload() {
					errors <- fmt.Errorf("reload kept the previous engine with valid sources: %v", reloader.Issues())
					return
				}
			}
		}()
	}
	for range 2 {
		go func() {
			defer wait.Done()
			for range 40 {
				value, err := reloader.Engine().Eval("(value)")
				if err != nil {
					errors <- err
					return
				}
				if value != "0" && value != "1" && value != "2" {
					errors <- fmt.Errorf("value = %q, want a value from one consistent load", value)
					return
				}
			}
		}()
	}
	wait.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
	if issues := reloader.Issues(); len(issues) != 0 {
		t.Fatalf("issues after concurrent valid reloads = %v", issues)
	}
}

func writeLispAtomic(path, content string) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".reload-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err := temporary.WriteString(content); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryPath, path)
}
