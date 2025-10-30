package main

import (
	"fmt"

	"Clean"
)

func printWorkspace(ws *[][]*string) {
	for _, row := range *ws {
		for _, item := range row {
			if item == nil {
				fmt.Print("|nil")
			} else {
				fmt.Print("|" + *item)
			}
		}
		fmt.Println("|")
	}
}

func main() {
	workspace := cmw.GenererateWorkSpace()

	printWorkspace(workspace)

	cleaned := Clean.CleanWorkSpace(workspace)

	printWorkspace(cleaned)
}
