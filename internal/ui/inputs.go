package ui

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Confirm(ctx context.Context, prompt string) (bool, error) {
	if err := requireTerminal("confirmation"); err != nil {
		return false, err
	}

	fmt.Fprintf(os.Stdout, "%s [y/N] ", prompt)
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

func Select(ctx context.Context, prompt string, options []string) (int, error) {
	if len(options) == 0 {
		return -1, fmt.Errorf("no options available")
	}
	if err := requireTerminal("selection"); err != nil {
		return -1, err
	}

	Line("%s:", prompt)
	for i, option := range options {
		Line("  %d) %s", i+1, option)
	}

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Fprintf(os.Stderr, "Choose between [1-%d] ", len(options))
		answerCh := make(chan string, 1)
		errCh := make(chan error, 1)
		go func() {
			answer, err := reader.ReadString('\n')
			if err != nil {
				errCh <- err
				return
			}
			answerCh <- answer
		}()

		select {
		case <-ctx.Done():
			return -1, ctx.Err()
		case err := <-errCh:
			return -1, err
		case answer := <-answerCh:
			answer = strings.TrimSpace(answer)
			idx, err := strconv.Atoi(answer)
			if err != nil || idx < 1 || idx > len(options) {
				Warn("Please enter a number between 1 and %d.", len(options))
				continue
			}
			return idx - 1, nil
		}
	}
}

func requireTerminal(action string) error {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return err
	}
	if fi.Mode()&os.ModeCharDevice == 0 {
		return fmt.Errorf("%s required when stdin is not a terminal", action)
	}
	return nil
}
