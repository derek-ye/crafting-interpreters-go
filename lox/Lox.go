package lox

import (
	"fmt"
	"os"
	"bufio"
)

// Lox functions ----------------------------
type Lox struct {
	hadError bool // defaults to false
}

func (l Lox) Main(args []string) error {
	if len(args) > 1 {
		fmt.Println("Usage: go run . [script]")
		os.Exit(64)
	} else if len(args) == 1 {
		return l.runFile(args[0])
	}
	return l.runPrompt()
}

func (l *Lox) runFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	l.run(string(content))
	if l.hadError {
		os.Exit(65)
	}
	return nil
}

func (l *Lox) runPrompt() error {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		l.run(line)
		l.hadError = false;
	}
}

func (l Lox) run(source string) {
	scanner := Scanner(source)
	tokens := scanner.ScanTokens()
	for _, token := range tokens {
		fmt.Println(token)
	}
}

func handleError(line int, message string) {
	report(line, "", message)
}

func report(line int, where string, message string) {
	fmt.Fprintln(os.Stderr, "[line " + string(line) + "] Error" + where + ": " + message);
}

// Scanner functions ----------------------------------
func NewScanner(source string) *Scanner {
    return &Scanner{
        source: source,
        // Could initialize other fields here
    }
}
