package main

import (
	"fmt"
	"os"
	"os/user"

	"eolissai.lang/src/repl"
)

func main() {
	user, err := user.Current()

	if err != nil {
		panic(err)
	}

	fmt.Printf("Hello %s! This is éolissai.lang!\nFeel free to type in commands\n", user.Username)
	repl.Start(os.Stdin, os.Stdout)
}
