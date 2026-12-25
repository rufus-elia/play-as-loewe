//go:build !windows

package main

import (
	"fmt"
	"os"
)

func steamRoots() []string    { return nil }
func savedGames() string      { return "" }
func gameRunning() bool       { return os.Getenv("PLAYASLOEWE_RUNNING") != "" } // for testing
func isLocked(err error) bool { return false }
func alert(msg string)        { fmt.Println(msg) }
