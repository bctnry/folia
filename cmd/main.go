package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path"

	. "github.com/bctnry/folia/folia_cmd"
)

func main() {
	fmt.Println("///  F O L I A")
	fmt.Println("///  s i m p l e   g o l a n g   w e b   a p p   a t   e a s e\033[0m")

	argparse := flag.NewFlagSet("folia", flag.ContinueOnError)
	argparse.Usage = func() {
		fmt.Fprintf(argparse.Output(), "Usage: folia [command]\n")
		argparse.PrintDefaults()
	}
	var output string
	argparse.StringVar(&output, "output", "",  "path of the output file to be generated")
	argparse.StringVar(&output, "o", "",  "path of the output file to be generated")
	var packageOverrideName string
	argparse.StringVar(&packageOverrideName, "package", "", "package name override")
	argparse.StringVar(&packageOverrideName, "p", "", "package name override")
	
	if err := argparse.Parse(os.Args[1:]); err != nil {
		log.Fatalf("Failed to parse command line arguments: %s", err)
	}
	mainCall := argparse.Args()
	if (len(mainCall) <= 0) {
		argparse.Usage()
		return
	}
	if output != "" && !path.IsAbs(output) {
		wd, _ := os.Getwd()
		output = path.Join(wd, output)
	}
	switch (mainCall[0]) {
	case "generate-template":
		if len(mainCall) < 2 {
			fmt.Printf("Usage: folia [options] generate-template [template-dir]\n")
			return
		}
		fmt.Println("<<Command:>> folia generate-template", mainCall[1])
		fmt.Printf("Generating template for files in %s...\n", mainCall[1])
		resultFilePath, err := GenerateTemplate(mainCall[1], output, packageOverrideName)
		if err != nil {
			fmt.Printf("Failed to generate template: %s\n", err)
			return
		}
		fmt.Printf("Done. Resulting file: %s\n", resultFilePath)
	case "pack-static":
		if len(mainCall) < 2 {
			fmt.Printf("Usage: folia [options] pack-static [static-dir]\n")
			return
		}
		fmt.Println("<<Command:>> folia pack-static", mainCall[1])
		fmt.Printf("Packing directory %s...\n", mainCall[1])
		resultFilePath, err := PackStatic(mainCall[1], output)
		if err != nil {
			fmt.Printf("Failed to pack static file: %s\n", err)
			return
		}
		fmt.Printf("Done. Resulting file: %s\n", resultFilePath)
	case "embed-static":
		if len(mainCall) < 3 {
			fmt.Printf("Usage: folia [options] embed-static [static-dir] [target-dir]\n")
			return
		}
		fmt.Println("<<Command:>> folia embed-static", mainCall[1], mainCall[2])
		fmt.Printf("Packing directory %s...\n", mainCall[1])
		resultFilePath, err := EmbedStatic(mainCall[1], mainCall[2], output, packageOverrideName)
		if err != nil {
			fmt.Printf("Failed to embed static file: %s\n", err)
			return
		}
		fmt.Printf("Done. Resulting file: %s\n", resultFilePath)
	}
}

