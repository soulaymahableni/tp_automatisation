package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	var items []struct{ Size int64; Path string }
	filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			items = append(items, struct{ Size int64; Path string }{info.Size(), path})
		}
		return nil
	})
	sort.Slice(items, func(i,j int) bool { return items[i].Size > items[j].Size })
	limit := 5
	if len(items) < 5 { limit = len(items) }
	for i:=0;i<limit;i++ {
		fmt.Printf("%d bytes\t%s\n", items[i].Size, items[i].Path)
	}
}
