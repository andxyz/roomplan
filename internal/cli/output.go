package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/andxyz/roomplan/internal/solver"
)

var isInteractive = func(cmd *cobra.Command) bool { // a variable, so that a test can answer the questions
	for _, stream := range []any{cmd.InOrStdin(), cmd.OutOrStdout()} {
		file, ok := stream.(*os.File)
		if !ok {
			return false
		}
		info, err := file.Stat()
		if err != nil || info.Mode()&os.ModeCharDevice == 0 {
			return false
		}
	}
	return true
}

func addFormatFlag(cmd *cobra.Command, asJSON *bool) {
	cmd.Flags().Func("format", "output format: text or json (default text)", func(value string) error {
		if value != "text" && value != "json" {
			return errors.New("the format is text or json")
		}
		*asJSON = value == "json"
		return nil
	})
	cmd.RegisterFlagCompletionFunc("format", cobra.FixedCompletions([]cobra.Completion{"text", "json"}, cobra.ShellCompDirectiveNoFileComp))
}

func writeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func writeHotels(w io.Writer, hotels []solver.Hotel) {
	for _, h := range hotels {
		fmt.Fprintf(w, "\n%s\n", h.Name)
		for _, r := range h.Rooms {
			room := fmt.Sprintf("%d (%d)", r.Position, r.Size)
			fmt.Fprintf(w, "  Room %-9s%s\n", room, cmp.Or(strings.Join(r.Students, ", "), "empty"))
		}
	}
}
