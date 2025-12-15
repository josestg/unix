package cat

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

type Stdio struct {
	Input  io.Reader
	Output io.Writer
	Error  io.Writer
}

func Start(stdio *Stdio, args []string) error {
	src := "-"
	if len(args) >= 1 {
		src = args[0]
	}

	ope, err := os.Open()

	switch src {
	default:
		f, err := os.Open(src)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(stdio.Output, f)
		if err != nil {
			return err
		}
	case "-":
		// buffer io. scanner
		s := bufio.NewScanner(stdio.Input)
		s.Split(bufio.ScanLines)
		for s.Scan() {
			line := s.Text()
			_, err := fmt.Fprintln(stdio.Output, line)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
