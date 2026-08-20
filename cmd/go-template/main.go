package main

import (
	"fmt"
	"os"

	"github.com/mikejoh/go-template/internal/buildinfo"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Printf("%s %s (%s)\n", buildinfo.Name, buildinfo.Version, buildinfo.GitSHA)
		return
	}
	fmt.Println("hello from go-template")
}
