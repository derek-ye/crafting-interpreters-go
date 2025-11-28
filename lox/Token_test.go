package lox

import (
	"testing"
)

func TestTokenCreation(t *testing.T) {
    tests := []struct {
        name      string
        tokenType TokenType
        lexeme    string
        literal   any
        line      int
    }{
        {"left paren", LEFT_PAREN, "(", nil, 1},
        {"string literal", STRING, "\"hello\"", "hello", 1},
        {"number literal", NUMBER, "123", 123.0, 2},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            token := NewToken(tt.tokenType, tt.lexeme, tt.literal, tt.line)
            
            if token.tokenType != tt.tokenType {
                t.Errorf("got tokenType %v, want %v", token.tokenType, tt.tokenType)
            }
            if token.lexeme != tt.lexeme {
                t.Errorf("got lexeme %v, want %v", token.lexeme, tt.lexeme)
            }
        })
    }
}