package main

import (
	"fmt"
	"syscall"
)

func main() {
	var stat syscall.Statfs_t
	if err := syscall.Statfs("/", &stat); err != nil {
		fmt.Println("Erreur:", err); return
	}
	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bavail * uint64(stat.Bsize) // available to unprivileged
	freePercent := float64(free) / float64(total) * 100
	threshold := 10.0
	if freePercent < threshold {
		fmt.Printf("ALERTE: espace libre %.2f%% < %.0f%%\n", freePercent, threshold)
	} else {
		fmt.Printf("OK: espace libre %.2f%%\n", freePercent)
	}
}
