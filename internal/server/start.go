package server

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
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

const LocalHost = "127.0.0.1" // only this computer can open this address

type Options struct {
	Host   string
	Port   int
	DB     string // empty for the default path
	NoOpen bool
	Files  fs.FS
}

var openBrowser = func(url string) error { // a variable, so that a test opens no browser
	return exec.Command("open", url).Run()
}

func Start(out io.Writer, o Options) error { // returns only for an error, or when Roomplan already runs
	if version, ok := runningVersion(o.Port); ok {
		fmt.Fprintf(out, "Roomplan is already running in another window (%s).\n", version)
		if o.Host != LocalHost {
			fmt.Fprintf(out, "To use --host %s, first stop it there.\n", o.Host)
		}
		show(out, fmt.Sprintf("http://localhost:%d", o.Port), o.NoOpen)
		return nil
	}
	db, err := storePath(o.DB)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(db), 0o700); err != nil { // the store holds names of students
		return err
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(o.Host, strconv.Itoa(o.Port)))
	if errors.Is(err, syscall.EADDRINUSE) {
		return fmt.Errorf("another program uses port %d. Choose another port, for example: roomplan_web --port %d", o.Port, o.Port+1)
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Roomplan is running. Press Ctrl+C to stop it.")
	local, network := addresses(listener.Addr().(*net.TCPAddr))
	show(out, local, o.NoOpen)
	for _, url := range network {
		fmt.Fprintln(out, "On your phone:   ", url)
	}
	fmt.Fprintln(out, "History store:   ", db)
	server := http.Server{Handler: (&Server{DB: db, Files: o.Files}).Handler(), ReadHeaderTimeout: 10 * time.Second}
	return server.Serve(listener)
}

func addresses(a *net.TCPAddr) (local string, network []string) {
	if !a.IP.IsUnspecified() && !a.IP.IsLoopback() {
		return "http://" + a.String(), nil
	}
	if a.IP.IsUnspecified() {
		all, _ := net.InterfaceAddrs()
		for _, address := range all {
			if ip, ok := address.(*net.IPNet); ok && ip.IP.To4() != nil && !ip.IP.IsLoopback() {
				network = append(network, fmt.Sprintf("http://%s:%d", ip.IP, a.Port))
			}
		}
	}
	return fmt.Sprintf("http://localhost:%d", a.Port), network
}

func show(out io.Writer, url string, noOpen bool) {
	fmt.Fprintln(out, "On this computer:", url)
	if noOpen {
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
