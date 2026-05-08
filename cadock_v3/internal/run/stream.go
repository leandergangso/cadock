package run

import (
	"bufio"
	"bytes"
	"io"
)

// streamReader captures reader output and optionally forwards each line.
func streamReader(reader io.Reader, forward OutputFunc, raw io.Writer) (string, error) {
	var buffer bytes.Buffer
	writers := []io.Writer{&buffer}

	if raw != nil {
		writers = append(writers, raw)
	}

	writer := io.MultiWriter(writers...)
	scanner := bufio.NewScanner(reader)

	for scanner.Scan() {
		line := scanner.Text()

		_, writeErr := writer.Write([]byte(line + "\n"))
		if writeErr != nil {
			return buffer.String(), writeErr
		}

		if forward != nil {
			forward(line)
		}
	}

	err := scanner.Err()
	if err != nil {
		return buffer.String(), err
	}

	return buffer.String(), nil
}
