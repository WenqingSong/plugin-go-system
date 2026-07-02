package main

import (
	"flag"
	"fmt"
	"os"
)

var (
	inputPath string
	listMode  bool
)

func init() {
	flag.StringVar(&inputPath, "input", "./examples/input.json", "input file path")
	flag.BoolVar(&listMode, "list", false, "list available plugins")
}

func main() {
	flag.Parse()

	fmt.Println("Plugin Runner - Project Skeleton Stage")

	if listMode {
		fmt.Println("plugin list is not implemented yet")
		os.Exit(0)
	}

	fmt.Printf("Input file: %s\n", inputPath)
	fmt.Println("This is the skeleton stage. Plugin loading and execution are not implemented yet.")
}
