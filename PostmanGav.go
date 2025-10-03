package main

import (
	"fmt"
	"os"
)

func main() {
	sourceDir := "./Source"
	destDir := "./Dest"

	listFiles, listFilesError := os.ReadDir(sourceDir)
	if listFilesError != nil {
		fmt.Println(listFilesError)
		os.Exit(1)
	}

	for _, file := range listFiles {
		sourceFile, sourceFileError := os.ReadFile(sourceDir + "/" + file.Name())
		if sourceFileError != nil {
			fmt.Println(sourceFileError)
			os.Exit(1)
		}

		fmt.Println("Moving", file.Name(), "to", destDir)

		destFileError := os.WriteFile(destDir+"/"+file.Name(), []byte(string(sourceFile)), 0666)
		if destFileError != nil {
			fmt.Println(destFileError)
			os.Exit(1)
		}

		os.Remove(sourceDir + "/" + file.Name())
	}

}
