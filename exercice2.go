package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	target := "/var/log/myapp"
	cutoff := time.Now().AddDate(0, 0, -7)
	err := filepath.Walk(target, func(path string, info os.FileInfo, err error) error {
		if err != nil { return nil }
		if !info.IsDir() && filepath.Ext(path) == ".log" {
			if info.ModTime().Before(cutoff) {
				fmt.Println("Delete:", path)
				os.Remove(path)
			}
		}
		return nil
	})
	if err != nil {
		fmt.Println("Erreur:", err)
	}
}
