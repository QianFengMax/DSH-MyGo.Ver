package main

import (
	"os"
	"time"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--hold" {
		for {
			if _, err := os.Stat(os.Args[2]); err == nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	if len(os.Args) == 3 && os.Args[1] == "--marker" {
		if err := os.WriteFile(os.Args[2], []byte("replacement application launched"), 0600); err != nil {
			os.Exit(2)
		}
	}
}
