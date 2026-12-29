package prompt

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"strings"
)

type Prompt struct {
	in  *bufio.Scanner
	out io.Writer
}

func New(in io.Reader, out io.Writer) *Prompt {
	return &Prompt{in: bufio.NewScanner(in), out: out}
}

func (p *Prompt) Ask(question string) (string, error) { // the error is io.EOF when the user presses Ctrl-D
	fmt.Fprint(p.out, question, " ")
	if !p.in.Scan() {
		fmt.Fprintln(p.out)
		return "", cmp.Or(p.in.Err(), io.EOF)
	}
	return strings.TrimSpace(p.in.Text()), nil
}

func (p *Prompt) Confirm(question string) (bool, error) {
	answer, err := p.Ask(question + " [y/N]")
	answer = strings.ToLower(answer)
	return answer == "y" || answer == "yes", err
}
