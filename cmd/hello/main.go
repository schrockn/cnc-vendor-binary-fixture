package main

import (
	"fmt"
	"os"
	"strings"
)

const version = "v1-main"

func main() {
	fmt.Printf("hello %s: %s\n", version, strings.Join(os.Args[1:], " "))
}
