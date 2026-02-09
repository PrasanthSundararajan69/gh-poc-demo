package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	fmt.Println("gh-poc-demo v1.0.0")
	fmt.Printf("user: %s\n", os.Getenv("USER"))
	fmt.Printf("os: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Println("status: ok")
}
