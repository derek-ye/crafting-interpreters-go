package token

type Token struct {
	type TokenType
	lexeme string
	literal any
	line int
}

func NewToken(tokenType TokenType, lexeme string, literal any, line int) *Token {
	return &Token {
        tokenType: tokenType,
        lexeme:    lexeme,
        literal:   literal,
        line:      line,
	}
}

func (t *Token) toString() string {
	return t.type + " " + t.lexeme + " " + t.literal;
}
