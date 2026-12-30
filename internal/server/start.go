package server

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Options struct {
	Port   int
	DB     string // empty for the default path
	NoOpen bool
}

var openBrowser = func(url string) error { // a variable, so that a test opens no browser
	return exec.Command("open", url).Run()
}

func Start(out io.Writer, o Options) error { // returns only for an error, or when Roomplan already runs
	if version, ok := runningVersion(o.Port); ok {
		fmt.Fprintf(out, "Roomplan is already running in another window (%s).\n", version)
		show(out, o)
		return nil
	}
	db, err := storePath(o.DB)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(db), 0o700); err != nil { // the store holds names of students
		return err
	}
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(o.Port)))
	if errors.Is(err, syscall.EADDRINUSE) {
		return fmt.Errorf("another program uses port %d. Choose another port, for example: roomplan_web --port %d", o.Port, o.Port+1)
	}
	if err != nil {
		return err
	}
	o.Port = listener.Addr().(*net.TCPAddr).Port
	fmt.Fprintln(out, "Roomplan is running. Press Ctrl+C to stop it.")
	show(out, o)
	fmt.Fprintln(out, "History store:   ", db)
	server := http.Server{Handler: (&Server{DB: db}).Handler(), ReadHeaderTimeout: 10 * time.Second}
	return server.Serve(listener)
}

func show(out io.Writer, o Options) {
	url := fmt.Sprintf("http://localhost:%d", o.Port)
	fmt.Fprintln(out, "On this computer:", url)
	if o.NoOpen {
		return
	}
	if err := openBrowser(url); err != nil {
		fmt.Fprintln(out, "Roomplan cannot open the browser. Open the address above.")
	}
}

func storePath(flag string) (string, error) {
	if path := cmp.Or(flag, os.Getenv("ROOMPLAN_DB")); path != "" {
		return filepath.Abs(path)
	}
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "roomplan", "roomplan.db"), err
}

func runningVersion(port int) (string, bool) {
	client := http.Client{Timeout: time.Second}
	response, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/api/version", port))
	if err != nil {
		return "", false
	}
	defer response.Body.Close()
	var body struct{ Version string }
	err = json.NewDecoder(io.LimitReader(response.Body, 1<<10)).Decode(&body)
	return body.Version, err == nil && strings.HasPrefix(body.Version, "roomplan ")
}
