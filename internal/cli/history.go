package cli

import (
	"fmt"
	"slices"
	"strconv"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/andxyz/roomplan/internal/plan"
	"github.com/andxyz/roomplan/internal/store"
)

func newHistoryCommand() *cobra.Command {
	var db string
	var asJSON bool
	outcomes := func() ([]store.Outcome, error) {
		return readStore(dbPath(db, "."), (*store.Store).Outcomes)
	}
	pairs := func() ([]store.PairCount, error) {
		return readStore(dbPath(db, "."), func(s *store.Store) ([]store.PairCount, error) { return s.PairCounts("", "") })
	}

	list := &cobra.Command{
		Use:   "list",
		Short: "List the saved outcomes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			saved, err := outcomes()
			if err != nil {
				return err
			}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), saved)
			}
			table := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(table, "ID\tMONTH\tNAME\tSEED\tSAVED")
			for _, o := range saved {
				fmt.Fprintf(table, "%d\t%s\t%s\t%s\t%s\n", o.ID, o.Month, o.Name, o.Seed, o.SavedAt)
			}
			return table.Flush()
		},
	}

	show := &cobra.Command{
		Use:   "show <id>",
		Short: "Show the rooms of one saved outcome",
		Args:  cobra.ExactArgs(1),
		ValidArgsFunction: func(*cobra.Command, []string, string) (ids []cobra.Completion, _ cobra.ShellCompDirective) {
			saved, _ := outcomes()
			for _, o := range saved {
				ids = append(ids, cobra.CompletionWithDesc(strconv.FormatInt(o.ID, 10), o.Month+" "+o.Name))
			}
			return ids, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			saved, err := outcomes()
			if err != nil {
				return err
			}
			i := slices.IndexFunc(saved, func(o store.Outcome) bool { return strconv.FormatInt(o.ID, 10) == args[0] })
			if i < 0 {
				return fmt.Errorf("no saved outcome has the ID %s", args[0])
			}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), saved[i])
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s, seed %s\n", saved[i].Month, saved[i].Name, saved[i].Seed)
			writeHotels(cmd.OutOrStdout(), saved[i].Hotels)
			return nil
		},
	}

	pairsCommand := &cobra.Command{
		Use:   "pairs [student]",
		Short: "Show how many times each pair roomed together",
		Args:  cobra.MaximumNArgs(1),
		ValidArgsFunction: func(*cobra.Command, []string, string) (names []cobra.Completion, _ cobra.ShellCompDirective) {
			counts, _ := pairs()
			for _, p := range counts {
				names = append(names, p.Students[:]...)
			}
			slices.Sort(names)
			return slices.Compact(names), cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			counts, err := pairs()
			if err != nil {
				return err
			}
			if len(args) == 1 {
				counts = slices.DeleteFunc(counts, func(p store.PairCount) bool {
					return !slices.ContainsFunc(p.Students[:], func(name string) bool { return plan.NameKey(name) == plan.NameKey(args[0]) })
				})
			}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), counts)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "TIMES  STUDENTS")
			for _, p := range counts {
				fmt.Fprintf(cmd.OutOrStdout(), "%-7d%s, %s\n", p.Times, p.Students[0], p.Students[1])
			}
			return nil
		},
	}

	history := &cobra.Command{Use: "history", Short: "Show the saved outcomes and pairs"}
	for _, cmd := range []*cobra.Command{list, show, pairsCommand} {
		addDBFlag(cmd, &db)
		addFormatFlag(cmd, &asJSON)
		history.AddCommand(cmd)
	}
	return history
}
