package main

import (
	"context"
	"fmt"
	"os"

	"github.com/yris-ops/yriser/internal/yriser"
)

func main() {
	if err := yriser.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Yriser:", err)
		os.Exit(1)
	}
}
