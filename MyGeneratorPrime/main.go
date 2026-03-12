package main

import (
	"flag"
	"fmt"
)

func main() {

	cliMode := flag.Bool("cli", false, "CLI mode")
	fileMode := flag.Bool("file", false, "File mode")

	name := flag.String("name", "", "Pirate name")
	prime := flag.String("prime", "", "Pirate bounty")
	img := flag.String("img", "", "Image path")

	path := flag.String("path", "", "CSV file path")

	flag.Parse()

	if *cliMode {
		if *name == "" || *prime == "" || *img == "" {
			fmt.Println("Missing arguments for CLI mode")
			return
		}
		generatePDF(*name, *prime, *img)
		return
	}

	if *fileMode {
		if *path == "" {
			fmt.Println("Missing CSV path")
			return
		}
		processCSV(*path)
		return
	}

	fmt.Println("You must choose -cli or -file")
}
