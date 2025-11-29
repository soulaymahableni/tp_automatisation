package main

import (
    "fmt"
    "os"
    "time"
)

func main() {
    f, err := os.OpenFile("/var/log/mon_script_go.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        fmt.Println("Erreur:", err)
        return
    }
    defer f.Close()
    f.WriteString(fmt.Sprintf("Script Go exécuté le %s\n", time.Now().Format("2006-01-02 15:04:05")))
}
