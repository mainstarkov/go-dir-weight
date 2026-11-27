package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

func run(args []string) error {

	if len(args) != 1 {
		return fmt.Errorf("usage: go-dir-weight DIRECTORY")
	}
	root := filepath.Clean(args[0])
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("expected a directory")
	}
	totals := map[string]int64{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		bucket := filepath.Dir(path)
		for bucket != root && filepath.Dir(bucket) != root && filepath.Dir(bucket) != bucket {
			bucket = filepath.Dir(bucket)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		totals[bucket] += info.Size()
		return nil
	})
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(totals))
	for key := range totals {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if totals[keys[i]] == totals[keys[j]] {
			return keys[i] < keys[j]
		}
		return totals[keys[i]] > totals[keys[j]]
	})
	for _, key := range keys {
		fmt.Printf("%d bytes  %s\n", totals[key], key)
	}

	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
