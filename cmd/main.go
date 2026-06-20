package main

import (
	"fmt"
	"os"

	"php-lsp/internal/html"
	"php-lsp/internal/terminal"
)

func main() {
	file, err := os.ReadFile("testdata/0001.html")
	if err != nil {
		panic(err)
	}
	contents := string(file)

	state := html.HTMLStateText
	for i, v := range contents {
		// Movement Logic
		switch state {
		case html.HTMLStateTagName:
			if v == ' ' {
				state = html.HTMLStateAttributeName
			} else if v == '>' || (v == '/' && contents[i+1] == '>') {
				state = html.HTMLStateText
			}
		case html.HTMLStateAttributeName:
			if v == '/' && contents[i+1] == '>' {
				state = html.HTMLStateText
			}

			if v == '"' && i > 1 && contents[i-1] == '=' {
				state = html.HTMLStateAttributeValue
			} else if v == '>' {
				state = html.HTMLStateText
			}
		case html.HTMLStateAttributeValue:
			if v == '"' && i > 1 && contents[i-1] != '\\' {
				state = html.HTMLStateAttributeName
			}
		case html.HTMLStateText:
			if v != ' ' && ((i > 2 && contents[i-1] == '/' && contents[i-2] == '<') || (i > 1 && contents[i-1] == '<' && v != '/')) {
				state = html.HTMLStateTagName
			}
		}

		// FMT logic
		switch state {
		case html.HTMLStateTagName:
			fmt.Print(terminal.ColorRed + string(v) + terminal.ColorReset)
		case html.HTMLStateAttributeName:
			if v != '=' {
				fmt.Print(terminal.ColorCyan + string(v) + terminal.ColorReset)
			} else {
				fmt.Print(string(v))
			}
		case html.HTMLStateAttributeValue:
			fmt.Print(terminal.ColorGreen + string(v) + terminal.ColorReset)
		case html.HTMLStateText:
			fmt.Print(terminal.ColorBlue + string(v) + terminal.ColorReset)
		}
	}
}
