package main

import (
	"os"

	"github.com/nomadx-ae/kubeqa/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
