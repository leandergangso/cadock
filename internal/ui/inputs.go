package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Confirm(prompt string) (bool, error) {
	if fi, err := os.Stdin.Stat(); err != nil {
		return false, err
	} else if fi.Mode()&os.ModeCharDevice == 0 {
		return false, fmt.Errorf("confirmation required when stdin is not a terminal")
	}

	Line("%s [y/N]", prompt)
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	answer = strings.TrimRight(strings.ToLower(answer), "\r\n")
	return answer == "y" || answer == "yes", nil
}
