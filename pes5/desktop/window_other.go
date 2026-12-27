//go:build !windows

// Solo para probar el servidor fuera de Windows: sin ventana ni diálogos.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func runWindow(url string)     { fmt.Println(url); select {} }
func documentsDir() string     { return filepath.Join(os.Getenv("HOME"), "Documents") }
func pickFile(string, bool) string { return "" }
func showError(message string) { fmt.Println(message) }

func spanishUI() bool { return true }

func tr(en bool, es, english string) string {
	if en {
		return english
	}
	return es
}
