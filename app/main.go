package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var CommandNotFound = "command not found"

func main() {
	fmt.Print("$ ")

	// read user's command
	command, err := bufio.NewReader(os.Stdin).ReadString('\n')

	// if there is an error, return
	if err != nil {
		return
	}

	// print the command and the error message
	fmt.Println(strings.TrimSpace(command) + ": " + CommandNotFound)

}
