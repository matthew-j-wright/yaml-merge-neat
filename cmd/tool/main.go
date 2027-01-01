package main
import (
	"bufio"
	"fmt"
	"os"
	"strings"
)
func main() {
	sc := bufio.NewScanner(os.Stdin)
	count := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" && len(line) < 77 { count++ }
	}
	fmt.Printf("proxy_latency=%d\n", count)
}