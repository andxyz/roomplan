package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/andxyz/roomplan/internal/server"
	"github.com/andxyz/roomplan/web"
)

func main() {
	flags := flag.NewFlagSet("roomplan_web", flag.ExitOnError)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Start the Roomplan web app on this computer and open it in the browser.\n\nUsage:\n  roomplan_web [flags]\n\nFlags:")
		flags.PrintDefaults()
	}
	o := server.Options{Files: web.Files()}
	flags.StringVar(&o.Host, "host", server.LocalHost, "`address` to listen on. With 0.0.0.0, each device on your network can open the app")
	flags.IntVar(&o.Port, "port", 7666, "`number` of the port to listen on")
	flags.StringVar(&o.DB, "db", "", "`file` of the history store (default $ROOMPLAN_DB or roomplan.db in your settings folder)")
	flags.BoolVar(&o.NoOpen, "no-open", false, "do not open the browser")
	version := flags.Bool("version", false, "print the version and stop")
	flags.Parse(os.Args[1:])
	if flags.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "Error: roomplan_web does not know %q\n\n", flags.Arg(0))
		flags.Usage()
		os.Exit(2)
	}

	if *version {
		fmt.Println(server.Version())
		return
	}
	if err := server.Start(os.Stdout, o); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
