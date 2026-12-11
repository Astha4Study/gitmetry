package main

import (
	"fmt"
)

// version is the current Gitmetry release version.
const version = "1.0.0"

// cmdVersion implements `gitmetry version`.
func (a *App) cmdVersion() error {
	fmt.Printf("Gitmetry version %s\n", version)
	return nil
}
