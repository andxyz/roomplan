package cli

import (
	"bytes"
	"io"
)

func Run(in io.Reader, args ...string) ([]byte, error) { // for a caller in the same process, which gets no notes
	var out bytes.Buffer
	root := NewRootCommand()
	root.SetArgs(args)
	root.SetIn(in)
	root.SetOut(&out)
	root.SetErr(io.Discard)
	err := root.Execute()
	return out.Bytes(), err
}
