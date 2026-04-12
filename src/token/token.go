package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	ILLEGAL TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"

	IDENT TokenType = "IDENT"
	INT   TokenType = "INT"

	BANG   TokenType = "!"
	ASSIGN TokenType = "="
	PLUS   TokenType = "+"
	MINUS  TokenType = "-"
	SLASH  TokenType = "/"
	AST    TokenType = "*"

	LT TokenType = "<"
	GT TokenType = ">"

	EQ        TokenType = "=="
	NOT_EQ    TokenType = "!="
	COMMA     TokenType = ","
	SEMICOLON TokenType = ";"

	LPAREN TokenType = "("
	RPAREN TokenType = ")"
	LBRACE TokenType = "{"
	RBRACE TokenType = "}"

	FUNCTION TokenType = "FUNCTION"
	LET      TokenType = "LET"
	IF       TokenType = "IF"
	ELSE     TokenType = "ELSE"
	TRUE     TokenType = "TRUE"
	FALSE    TokenType = "FALSE"
	RETURN   TokenType = "RETURN"
)

var keywords = map[string]TokenType{
	"nthirho":  FUNCTION,
	"nyika":    LET,
	"loko":     IF,
	"kumbe":    ELSE,
	"ntiyiso":  TRUE,
	"mavunwa":  FALSE,
	"thlelisa": RETURN,
}

func LookupIDENT(word string) TokenType {
	if keywordType, ok := keywords[word]; ok {
		return keywordType
	}
	return IDENT
}
