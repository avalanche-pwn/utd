package console

import "strings"

type TokenState uint

const (
	TokenValid TokenState = iota
	TokenInvalid
	TokenPartial
)

type Token struct {
	State    TokenState
	Excepted []string
}

type Parsable interface {
	Parse(string) (Token, string)
}

type Literal struct {
	Value string
}

func diffIdx(s string, prefix string) int {
	limit := min(len(s), len(prefix))
	for i := range limit {
		if s[i] != prefix[i] {
			return i
		}
	}
	return limit
}

func (l Literal) Parse(input string) (Token, string) {
	if strings.TrimSpace(input) == "" && input != ""{
		return Token{TokenPartial, []string{l.Value}}, input
	}
	input = strings.TrimLeft(input, " \n\t\r")
	if idx := diffIdx(input, l.Value); idx == len(l.Value) {
		return Token{TokenValid, []string{}}, input[len(l.Value):]
	} else if idx != 0 && len(input) < len(l.Value) && len(input) == idx {
		return Token{TokenPartial, []string{l.Value[idx:]}}, input
	}
	return Token{TokenInvalid, []string{}}, input
}

type AndParsable struct {
	parsables []Parsable
}

type OrParsable struct {
	parsables []Parsable
}

func (p AndParsable) Parse(input string) (Token, string) {
	var t Token
	input_copy := input
	for i := 0; i < len(p.parsables); i++ {
		t, input_copy = p.parsables[i].Parse(input_copy)
		switch t.State {
		case TokenInvalid:
			return Token{TokenInvalid, []string{}}, input
		case TokenPartial:
			return t, input
		}
	}
	return Token{TokenValid, []string{}}, input_copy
}

func (p OrParsable) Parse(input string) (Token, string) {
	var t Token
	possibilites := []string{}
	input_copy := input
	for i := 0; i < len(p.parsables); i++ {
		t, input_copy = p.parsables[i].Parse(input_copy)
		switch t.State {
		case TokenValid:
			return t, input_copy
		case TokenPartial:
			possibilites = append(possibilites, t.Excepted...)
		}
	}
	if len(possibilites) > 0 {
		return Token{TokenPartial, possibilites}, input
	}
	return Token{TokenInvalid, possibilites}, input
}
