package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	url := "https://example.com"
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("Erreur:", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		fmt.Println(url, "accessible (200)")
	} else {
		fmt.Println(url, "retourne", resp.StatusCode)
	}
}
