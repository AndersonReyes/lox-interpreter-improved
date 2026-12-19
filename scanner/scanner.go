package scanner

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"regexp"
	"strings"
)

var alphanumRe = regexp.MustCompile(`^[_a-zA-Z0-9]`)
var digitOrPeriod = regexp.MustCompile(`^[0-9\.]`)

type TokenType string

const (
	TokenTypeLeftParen    TokenType = "("
	TokenTypeRightParen   TokenType = ")"
	TokenTypeLeftBrace    TokenType = "{"
	TokenTypeRightBrace   TokenType = "}"
	TokenTypeComma        TokenType = "Comma"
	TokenTypeDot          TokenType = "Period"
	TokenTypeMinus        TokenType = "Minus"
	TokenTypePlus         TokenType = "Plus"
	TokenTypeSemicolon    TokenType = ";"
	TokenTypeSlash        TokenType = "/"
	TokenTypeStar         TokenType = "*"
	TokenTypeBang         TokenType = "!"
	TokenTypeBangEqual    TokenType = "!="
	TokenTypeEqual        TokenType = "="
	TokenTypeEqualEqual   TokenType = "=="
	TokenTypeGreater      TokenType = ">"
	TokenTypeGreaterEqual TokenType = ">="
	TokenTypeLess         TokenType = "<"
	TokenTypeLessEqual    TokenType = "<="
	TokenTypeIdentifier   TokenType = "Identifier"
	TokenTypeString       TokenType = "TypeString"
	TokenTypeNumber       TokenType = "TypeNumber"
	TokenTypeQuestionMark TokenType = "?"
	// KEYWORDS
	TokenTypeAnd    TokenType = "and"
	TokenTypeClass  TokenType = "class"
	TokenTypeElse   TokenType = "else"
	TokenTypeFalse  TokenType = "false"
	TokenTypeFun    TokenType = "fun"
	TokenTypeFor    TokenType = "for"
	TokenTypeIf     TokenType = "if"
	TokenTypeNil    TokenType = "nil"
	TokenTypeOr     TokenType = "or"
	TokenTypePrint  TokenType = "print"
	TokenTypeReturn TokenType = "return"
	TokenTypeSuper  TokenType = "super"
	TokenTypeThis   TokenType = "this"
	TokenTypeTrue   TokenType = "true"
	TokenTypeVar    TokenType = "var"
	TokenTypeWhile  TokenType = "while"
	// to detect errors / invalid tokens
	TokenTypeUnrecognized TokenType = "Unknown"
	TokenTypeComment      TokenType = "Comment"
	TokenTypeIgnore       TokenType = "IgnoreThisChar"
	TokenTypeEof          TokenType = "Eof"
	TokenTypeNewLine      TokenType = "\\n"
)

var keywords = map[TokenType]struct{}{
	TokenTypeAnd:    struct{}{},
	TokenTypeClass:  struct{}{},
	TokenTypeElse:   struct{}{},
	TokenTypeFalse:  struct{}{},
	TokenTypeFun:    struct{}{},
	TokenTypeFor:    struct{}{},
	TokenTypeIf:     struct{}{},
	TokenTypeNil:    struct{}{},
	TokenTypeOr:     struct{}{},
	TokenTypePrint:  struct{}{},
	TokenTypeReturn: struct{}{},
	TokenTypeSuper:  struct{}{},
	TokenTypeThis:   struct{}{},
	TokenTypeTrue:   struct{}{},
	TokenTypeVar:    struct{}{},
	TokenTypeWhile:  struct{}{},
}

type Token struct {
	tokType TokenType
	lexeme  string
	line    int
}

type Scanner struct {
	currentLine   int
	currentColumn int
	state         *ScannerState
}

func NewScanner(reader *bufio.Reader) (*Scanner, error) {
	_ = log.Flags()
	state, err := NewScannerState(reader)

	if err != nil {
		return nil, err
	}
	s := &Scanner{state: state, currentLine: 1}
	return s, nil
}

func (s *Scanner) parseToken() (Token, error) {
	// fmt.Printf("head={%s}, peek={%s}\n", s.state.Head(), s.state.Peek())
	switch s.state.Head() {
	case "":
		return Token{}, io.EOF
	case " ", "\r", "\t", "\n":
		tok := Token{
			tokType: TokenTypeIgnore,
			lexeme:  s.state.Head(),
			line:    s.currentLine,
		}

		if s.state.Head() == "\n" {
			s.currentLine += 1
			s.currentColumn = 1
		}

		s.state.Move(1)

		return tok, nil

	case "(":
		s.state.Move(1)
		return Token{
			tokType: TokenTypeLeftParen,
			lexeme:  "",
			line:    s.currentLine,
		}, nil
	case ")":
		s.state.Move(1)
		return Token{
			tokType: TokenTypeRightParen,
			lexeme:  "",
			line:    s.currentLine,
		}, nil
	case "{":
		s.state.Move(1)
		return Token{
			tokType: TokenTypeLeftBrace,
			lexeme:  "",
			line:    s.currentLine,
		}, nil
	case "}":
		s.state.Move(1)
		return Token{
			tokType: TokenTypeRightBrace,
			lexeme:  "",
			line:    s.currentLine,
		}, nil
	case ",":
		s.state.Move(1)
		return Token{
			tokType: TokenTypeComma,
			lexeme:  ",",
			line:    s.currentLine,
		}, nil
	case ".":
		s.state.Move(1)
		return Token{
			tokType: TokenTypeDot,
			lexeme:  ".",
			line:    s.currentLine,
		}, nil
	case "-":
		s.state.Move(1)
		return Token{
			tokType: TokenTypeMinus,
			lexeme:  "-",
			line:    s.currentLine,
		}, nil
	case "+":
		s.state.Move(1)
		return Token{
			tokType: TokenTypePlus,
			lexeme:  "+",
			line:    s.currentLine,
		}, nil
	case ";":
		s.state.Move(1)
		return Token{
			tokType: TokenTypeSemicolon,
			lexeme:  "",
			line:    s.currentLine,
		}, nil
	case "*":
		s.state.Move(1)
		return Token{
			tokType: TokenTypeStar,
			lexeme:  "",
			line:    s.currentLine,
		}, nil
	case "!":
		if s.state.Peek() == "=" {
			s.state.Move(2)
			return Token{
				tokType: TokenTypeBangEqual,
				lexeme:  "",
				line:    s.currentLine,
			}, nil
		} else {
			s.state.Move(1)
			return Token{
				tokType: TokenTypeBang,
				lexeme:  "",
				line:    s.currentLine,
			}, nil
		}
	case "=":
		if s.state.Peek() == "=" {
			s.state.Move(2)
			return Token{
				tokType: TokenTypeEqualEqual,
				lexeme:  "",
				line:    s.currentLine,
			}, nil
		} else {
			s.state.Move(1)
			return Token{
				tokType: TokenTypeEqual,
				lexeme:  "",
				line:    s.currentLine,
			}, nil
		}
	case "<":
		if s.state.Peek() == "=" {
			s.state.Move(2)
			return Token{
				tokType: TokenTypeLessEqual,
				lexeme:  "",
				line:    s.currentLine,
			}, nil
		} else {
			s.state.Move(1)
			return Token{
				tokType: TokenTypeLess,
				lexeme:  "",
				line:    s.currentLine,
			}, nil
		}
	case ">":
		if s.state.Peek() == "=" {
			s.state.Move(2)
			return Token{
				tokType: TokenTypeGreaterEqual,
				lexeme:  "",
				line:    s.currentLine,
			}, nil
		} else {
			s.state.Move(1)
			return Token{
				tokType: TokenTypeGreater,
				lexeme:  "",
				line:    s.currentLine,
			}, nil
		}
	case "/":
		// Handle comments
		if s.state.Peek() == "/" || s.state.Peek() == "*" {
			isBlock := s.state.Peek() == "*"
			s.state.Move(2)
			block, err := s.parseComment(isBlock)
			if err != nil {
				return Token{}, err
			}
			return Token{
				tokType: TokenTypeComment,
				lexeme:  block,
				line:    s.currentLine,
			}, nil

		} else {
			return Token{
				tokType: TokenTypeSlash,
				lexeme:  "",
				line:    s.currentLine,
			}, nil
		}
	case "\"": // String literals
		stringLit, err := s.parseString()
		if err != nil {
			return Token{}, err
		}

		return Token{
			tokType: TokenTypeString,
			lexeme:  stringLit,
			line:    s.currentLine,
		}, nil
	case "0", "1", "2", "3", "4", "5", "6", "7", "8", "9":
		num, err := s.parseNumber()
		if err != nil {
			return Token{}, err
		}

		return Token{
			tokType: TokenTypeNumber,
			lexeme:  num,
			line:    s.currentLine,
		}, nil
	default:
		lexeme, err := s.parseIdentifier()
		if err != nil {
			return Token{}, err
		}

		tokType := TokenType(lexeme)
		_, is_keyword := keywords[tokType]
		if !is_keyword {
			tokType = TokenTypeIdentifier
		}

		return Token{
			tokType: tokType,
			lexeme:  lexeme,
			line:    s.currentLine,
		}, nil
	}
}

func (s *Scanner) parseComment(isBlock bool) (string, error) {
	builder := strings.Builder{}
	builder.WriteString(s.state.Head())
	for {
		c, err := s.state.GetNext()

		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			} else {
				return "", errors.Join(err, reportError(s.currentLine, s.currentColumn, builder.String(), "error parsing comment"))
			}
		}

		if isBlock && c == "*" && s.state.Peek() == "/" {
			s.state.Move(2)
			break
		}

		if !isBlock && c == "\n" {
			break
		}

		builder.WriteString(c)
	}

	return builder.String(), nil
}

func (s *Scanner) parseIdentifier() (string, error) {
	builder := strings.Builder{}
	builder.WriteString(s.state.Head())

	for {
		c, err := s.state.GetNext()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break

			}
			return "", reportError(s.currentLine, s.currentColumn, builder.String(), "error parsing identifier")
		}

		if !alphanumRe.MatchString(c) {
			break
		}

		builder.WriteString(c)
	}

	matched := builder.String()

	if digitOrPeriod.MatchString(matched) {
		return "", reportError(s.currentLine, s.currentColumn, matched, "invalid start of identifier")
	}

	return matched, nil

}

func (s *Scanner) parseNumber() (string, error) {
	builder := strings.Builder{}
	builder.WriteString(s.state.Head())

	alreadyHasPeriod := s.state.Head() == "."
	for {
		c, err := s.state.GetNext()

		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return "", errors.Join(err, reportError(s.currentLine, s.currentColumn, builder.String(), "error parsing number"))
		}

		if !digitOrPeriod.MatchString(c) {
			break
		}

		if c == "." {
			if alreadyHasPeriod {
				return "", reportError(s.currentLine, s.currentColumn, builder.String(), "invalid number, duplicate periods")
			} else {
				alreadyHasPeriod = true
			}
		}

		builder.WriteString(c)
	}

	return builder.String(), nil
}

func (s *Scanner) parseString() (string, error) {
	builder := strings.Builder{}

	for {
		c, err := s.state.GetNext()
		// fmt.Printf("char {%s}, error {%+v}\n", c, err)

		if err != nil {
			if errors.Is(err, io.EOF) {
				return "", errors.Join(err, reportError(s.currentLine, s.currentColumn, builder.String(), "unterminated string. Last character read"))
			}
			return "", errors.Join(err, reportError(s.currentLine, s.currentColumn, builder.String(), "error parsing string"))
		}

		//log.Printf("string] c={%s}, nextcurrent={%s}, line: %d\n", s.currChar, s.nextChar, s.currentLine)

		if c == "\"" {
			// consume closing quote
			s.state.Move(1)
			break
		}

		if c == "\n" {
			s.currentColumn = 0
		}

		builder.WriteString(c)
	}

	return builder.String(), nil
}

func (s *Scanner) Scan() (Token, error) {
	// log.Printf("Scan() {%s} -> {%s}", s.state.Head(), s.state.Peek())

	tok, err := s.parseToken()
	if err != nil {
		return Token{}, err
	}

	return tok, nil

}

func (s *Scanner) ScanAll() ([]Token, error) {
	tokens := []Token{}
	for {
		tok, err := s.Scan()

		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}

		tokens = append(tokens, tok)
	}
	return tokens, nil

}

func reportError(line int, column int, where string, message string) error {
	msg := fmt.Sprintf("[line %d, column %d] Error near \"%s\": %s", line, column, where, message)
	//log.Print(msg)
	return errors.New(msg)
}
