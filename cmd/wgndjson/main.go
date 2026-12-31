package main
import ("bufio"; "encoding/json"; "fmt"; "os"; "strings")
func main() {
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "PublicKey") {
			parts := strings.SplitN(line, "=", 2)
			b, _ := json.Marshal(map[string]string{"pubkey": strings.TrimSpace(parts[1])})
			fmt.Println(string(b))
		}
	}
}