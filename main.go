package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func waitToExit() {
	fmt.Println("\nPritisnite Enter za izhod...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Uporaba: Prosimo, povlecite in spustite vsaj 2 PDF datoteki na to programsko ikono.")
		waitToExit()
		return
	}

	// Gather input files from arguments
	inputFiles := os.Args[1:]
	var pdfFiles []string

	for _, file := range inputFiles {
		if strings.ToLower(filepath.Ext(file)) == ".pdf" {
			pdfFiles = append(pdfFiles, file)
		}
	}

	if len(pdfFiles) < 2 {
		fmt.Println("Napaka: Za združevanje sta potrebni vsaj 2 PDF datoteki.")
		fmt.Printf("Najdenih %d PDF datotek(e).\n", len(pdfFiles))
		waitToExit()
		return
	}

	// Info from the first file
	firstFile := pdfFiles[0]
	dir := filepath.Dir(firstFile)
	ext := filepath.Ext(firstFile) // usually .pdf
	baseName := strings.TrimSuffix(filepath.Base(firstFile), ext)

	// Format timestamp: e.g. YYYY-MM-DD_HH-MM-SS
	timestamp := time.Now().Format("2006-01-02_15-04-05")

	// Output filename
	outFilename := fmt.Sprintf("%s - %s%s", baseName, timestamp, ext)
	outPath := filepath.Join(dir, outFilename)

	fmt.Println("Začenjam združevanje PDF datotek...")
	for i, f := range pdfFiles {
		fmt.Printf(" [%d] %s\n", i+1, filepath.Base(f))
	}

	err := api.MergeCreateFile(pdfFiles, outPath, false, nil)
	if err != nil {
		fmt.Printf("\nPrišlo je do napake med združevanjem: %v\n", err)
		waitToExit()
		return
	}

	fmt.Printf("\nUspeh! Združen PDF je shranjen kot:\n%s\n\n", outPath)
	//waitToExit()
	// Program ends here on success, which will close the window automatically
}
