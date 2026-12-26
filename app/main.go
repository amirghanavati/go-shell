package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := runREPL(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func runREPL(input io.Reader, output io.Writer) error {
	reader := bufio.NewReader(input)
	for {
		if _, err := fmt.Fprint(output, "$ "); err != nil {
			return err
		}
		// Read one line and leave command handling for a later stage.
		if _, err := reader.ReadString('\n'); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}
