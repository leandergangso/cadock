package ui

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
)

func Confirm(ctx context.Context, prompt string) (bool, error) {
	if fi, err := os.Stdin.Stat(); err != nil {
		return false, err
	} else if fi.Mode()&os.ModeCharDevice == 0 {
		return false, fmt.Errorf("confirmation required when stdin is not a terminal")
	}

	Line("%s [y/N]", prompt)
	answerCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		reader := bufio.NewReader(os.Stdin)
		answer, err := reader.ReadString('\n')
		if err != nil {
			errCh <- err
			return
		}
		answerCh <- answer
	}()

	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case err := <-errCh:
		return false, err
	case answer := <-answerCh:
		answer = strings.TrimSpace(strings.ToLower(answer))
		return answer == "y" || answer == "yes", nil
	}
}
