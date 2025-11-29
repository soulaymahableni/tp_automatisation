package main
import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)
func main() {
	user := "omelkir"
	if len(os.Args)>1 { user = os.Args[1] }
	out, err := exec.Command("pgrep","-u",user).Output()
	if err != nil {
		fmt.Println("0") // pas de processus ou erreur
		return
	}
	lines := strings.Split(strings.TrimSpace(string(out)),"\n")
	fmt.Println(len(lines))
}
