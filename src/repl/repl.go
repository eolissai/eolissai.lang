package repl

import (
	"bufio"
	"fmt"
	"io"

	"eolissai.lang/src/lexer"
	"eolissai.lang/src/token"
)

const PROMPT = ">>> "

func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)

	for {
		fmt.Printf(PROMPT)
		scanned := scanner.Scan()
		if !scanned {
			return
		}

		line := scanner.Text()

		analyser := lexer.NewLexer(line)

		for tok := analyser.NextToken(); tok.Type != token.EOF; tok = analyser.NextToken() {
			fmt.Printf("%+v\n", tok)
		}
	}
}
