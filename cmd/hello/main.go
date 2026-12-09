package main

import (
	"fmt"
	"os"
	"strings"
)

const version = "v3-pr"

func main() {
	fmt.Printf("hello %s: %s\n", version, strings.Join(os.Args[1:], " "))
}
