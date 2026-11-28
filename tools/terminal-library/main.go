// Command terminal-library stages MyGo's verified terminal renderer next to an app.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/plugins/terminal"
)

func main() {
	if err := stage(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func stage() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: terminal-library <application directory>")
	}
	source, err := terminal.LibraryPath()
	if err != nil {
		return err
	}
	destination, err := filepath.Abs(filepath.Join(os.Args[1], filepath.Base(source)))
	if err != nil {
		return err
	}
	source, err = filepath.Abs(source)
	if err != nil || source == destination {
		return err
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.Create(destination)
	if err != nil {
		return err
	}
	_, err = io.Copy(output, input)
	closed := output.Close()
	if err != nil {
		return err
	}
	return closed
}
