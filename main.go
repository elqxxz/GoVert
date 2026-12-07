package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"strings"

	"github.com/sqweek/dialog"
)

func main() {

	useGUI := flag.Bool("g", false, "Use native OS file picker")
	flag.Parse()

	var inputPath string
	var err error
	if *useGUI {
		inputPath, err = dialog.File().Title("Select source file").Load()
	} else {
		inputPath, err = promptSourceFile()
	}

	if err != nil {
		log.Fatal(err)
	}

	srcExt := strings.TrimPrefix(strings.ToLower(filepath.Ext(inputPath)), ".")
	availableFormats := getReachableFormats(srcExt, converters)

	if len(availableFormats) == 0 {
		fmt.Printf("No converison routes found for .%s\n", srcExt)
		waitForAnyKey()
		return
	}

	targetFormat, outputPath, err := promptConversionOptions(inputPath, srcExt, availableFormats, *useGUI)
	if err != nil {
		log.Fatal(err)
	}

	route := findConversionRoute(srcExt, targetFormat, converters)
	fmt.Printf("\nRoute: %s -> %s (%d step(s))\n", srcExt, targetFormat, len(route))

	if err := executeRoute(inputPath, outputPath, route); err != nil {
		fmt.Printf("Conversion failed: %v\n", err)
		waitForAnyKey()
		return
	}

	fmt.Printf("Saved to: %s\n", outputPath)
	waitForAnyKey()
}
