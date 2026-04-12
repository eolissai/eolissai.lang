package lexer

import (
	"testing"

	"eolissai.lang/src/token"
)

func TestNextToken(t *testing.T) {
	input := `
		nyika five = 5;
		nyika ten = 10;

		nyika add = nthirho(x,y) {
			x + y
		}

		nyika result = add(five, ten)
		!-/*5;
		5 < 10 > 5;

		loko (5 < 10) {
			thlelisa ntiyiso;
		} kumbe {
			thlelisa mavunwa;
		}

		10 == 10;
		10 != 9;
		`
	tests := []token.Token{
		{token.LET, "nyika"},
		{token.IDENT, "five"},
		{token.ASSIGN, "="},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},
		{token.LET, "nyika"},
		{token.IDENT, "ten"},
		{token.ASSIGN, "="},
		{token.INT, "10"},
		{token.SEMICOLON, ";"},
		{token.LET, "nyika"},
		{token.IDENT, "add"},
		{token.ASSIGN, "="},
		{token.FUNCTION, "nthirho"},
		{token.LPAREN, "("},
		{token.IDENT, "x"},
		{token.COMMA, ","},
		{token.IDENT, "y"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},
		{token.IDENT, "x"},
		{token.PLUS, "+"},
		{token.IDENT, "y"},
		{token.RBRACE, "}"},
		{token.LET, "nyika"},
		{token.IDENT, "result"},
		{token.ASSIGN, "="},
		{token.IDENT, "add"},
		{token.LPAREN, "("},
		{token.IDENT, "five"},
		{token.COMMA, ","},
		{token.IDENT, "ten"},
		{token.RPAREN, ")"},
		{token.BANG, "!"},
		{token.MINUS, "-"},
		{token.SLASH, "/"},
		{token.AST, "*"},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},
		{token.INT, "5"},
		{token.LT, "<"},
		{token.INT, "10"},
		{token.GT, ">"},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},
		{token.IF, "loko"},
		{token.LPAREN, "("},
		{token.INT, "5"},
		{token.LT, "<"},
		{token.INT, "10"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},
		{token.RETURN, "thlelisa"},
		{token.TRUE, "ntiyiso"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.ELSE, "kumbe"},
		{token.LBRACE, "{"},
		{token.RETURN, "thlelisa"},
		{token.FALSE, "mavunwa"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.INT, "10"},
		{token.EQ, "=="},
		{token.INT, "10"},
		{token.SEMICOLON, ";"},
		{token.INT, "10"},
		{token.NOT_EQ, "!="},
		{token.INT, "9"},
		{token.SEMICOLON, ";"},
		{token.EOF, ""},
	}

	analyser := NewLexer(input)

	for idx, testingToken := range tests {

		tok := analyser.NextToken()

		if tok.Type != testingToken.Type {
			t.Fatalf("Tests[%d] - TokenType Wrong. Expected=%q, Got=%q", idx, testingToken.Type, tok.Type)
		}
		if tok.Literal != testingToken.Literal {
			t.Fatalf("Tests[%d] - TokenLiteral Wrong. Expected=%q, Got=%q", idx, testingToken.Literal, tok.Literal)
		}
	}
}
