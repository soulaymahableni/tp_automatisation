package main
import (
	"fmt"
	"os/exec"
)
func main() {
	service := "nginx"
	exec.Command("sudo","systemctl","restart",service).Run()
	out, _ := exec.Command("systemctl","is-active",service).Output()
	fmt.Println(service, string(out))
}
