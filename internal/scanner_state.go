package scanner

import (
	"bufio"
	"errors"
	"fmt"
	"io"
)

type ScannerState struct {
	reader *bufio.Reader
	head   string
	next   string
}

func NewScannerState(reader *bufio.Reader) (*ScannerState, error) {

	state := &ScannerState{
		reader: reader,
	}
	// Load head and next charsjk
	_, err := state.GetNext()
	if err != nil {
		return nil, err
	}

	_, err = state.GetNext()
	if err != nil {
		return nil, err
	}

	return state, nil
}

func (s *ScannerState) Head() string {
	return s.head
}

func (s *ScannerState) Peek() string {
	return s.next
}

func (s *ScannerState) GetNext() (string, error) {

	s.head = s.next
	r, _, err := s.reader.ReadRune()
	if err != nil {
		if err == io.EOF {
			s.next = ""
			// check if we still have one last char in the buffer
			if s.head == "" {
				return "", io.EOF
			}
			return s.head, nil
		}
		
		return "", errors.Join(err, fmt.Errorf("failed to read next character from reader"))
	}

	s.next = string(r)
	return s.head, nil 
}

func (s *ScannerState) Move(n int) {

	for range n {
		_, _ = s.GetNext()
	}
}
