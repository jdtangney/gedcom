package main

import "fmt"

// Version is bumped by hand in every commit that fixes a bug or adds a feature.
const Version = "1.0.0"

func runVersionCommand() {
	fmt.Println(Version)
}
