package days

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Day19() {
	var fileName string
	if os.Getenv("MODE") == "TEST" {
		fileName = "../inputfiles/Day19Sample.txt"
	} else {
		fileName = "../inputfiles/Day19.txt"
	}
	f, _ := os.Open(fileName)
	defer f.Close()
	scanner := bufio.NewScanner(f)
	var towelsAvailableFound bool
	var towelsAvailable []string
	var towelDesigns []string
	for scanner.Scan() {
		if !towelsAvailableFound {
			towels := strings.Split(scanner.Text(), ", ")
			for _, towel := range towels {
				towelsAvailable = append(towelsAvailable, towel)
			}
			towelsAvailableFound = true
		} else if scanner.Text() != "" {
			towelDesigns = append(towelDesigns, scanner.Text())
		}
	}
	fmt.Println()
}
