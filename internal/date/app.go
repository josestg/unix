package date

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"time"
)

type Stdio struct {
	Input  io.Reader
	Output io.Writer
	Error  io.Writer
}

func Start(stdio *Stdio, args []string) error {
	fs := flag.NewFlagSet("date", flag.ContinueOnError)
	ff := fs.String("f", "unix", "the time format (unix/datetime/rfc)") // -f atau --f
	err := fs.Parse(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	switch *ff {
	default:
		return errors.New("unrecognized format")
	case "unix":
		unix := time.Now().Unix()
		fmt.Fprintln(stdio.Output, unix)
	case "datetime":
		s := time.Now().Format(time.DateTime)
		fmt.Fprintln(stdio.Output, s)
	case "rfc":
		s := time.Now().Format(time.RFC3339)
		fmt.Fprintln(stdio.Output, s)
	}
	return nil
}
