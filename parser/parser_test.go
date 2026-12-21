package parser

import (
	"monkey/lexer"
	"testing"
)

func TestStatement(t *testing.T) {
	intput := `
	let x = 5;
	let y = 10;
	let foobar = 838383;
	`
	l := lexer.New(intput)
	p := New(l)
	program := p.ParseProgram()
	if program == nil {
		t.Fatalf("ParseProgram() returned nil")
	}

	if len(program.Statements) != 3 {
		t.Fatalf("program.Statements does not contain 3 statements. got = %d", len(program.Statements))
	}
}
