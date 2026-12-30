package server

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestStorePath(t *testing.T) {
	t.Setenv("ROOMPLAN_DB", "")
	settings, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	check := func(flag, want string) {
		t.Helper()
		if got, err := storePath(flag); err != nil || got != want {
			t.Errorf("got %s and %v, want %s", got, err, want)
		}
	}
	check("", filepath.Join(settings, "roomplan", "roomplan.db"))
	t.Setenv("ROOMPLAN_DB", "/env/roomplan.db")
	check("", "/env/roomplan.db")
	check("/flag/roomplan.db", "/flag/roomplan.db")
}

func startServer(t *testing.T, o Options) (port int, lines *bufio.Scanner) {
	t.Helper()
	out, in := io.Pipe()
	go func() { in.CloseWithError(Start(in, o)) }() // the server runs until the test program stops
	lines = bufio.NewScanner(out)
	for lines.Scan() {
		if address, ok := strings.CutPrefix(lines.Text(), "On this computer: "); ok {
			return portOf(t, address), lines
		}
	}
	t.Fatalf("the server did not start: %v", lines.Err())
	return 0, nil
}

func portOf(t *testing.T, address string) int {
	t.Helper()
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func TestStart(t *testing.T) {
	var opened []string
	real := openBrowser
	openBrowser = func(url string) error { opened = append(opened, url); return nil }
	defer func() { openBrowser = real }()

	db := filepath.Join(t.TempDir(), "new folder", "roomplan.db")
	port, lines := startServer(t, Options{Host: LocalHost, DB: db, NoOpen: true})
	if lines.Scan(); lines.Text() != "History store:    "+db {
		t.Errorf("got the line %q", lines.Text())
	}
	if info, err := os.Stat(filepath.Dir(db)); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("folder of the history store: %v, %v", info, err)
	}
	if version, ok := runningVersion(port); !ok || version != Version() {
		t.Errorf("got version %q", version)
	}

	var out bytes.Buffer
	if err := Start(&out, Options{Host: LocalHost, Port: port}); err != nil || !strings.Contains(out.String(), "already running") {
		t.Errorf("second start: %v\n%s", err, &out)
	}
	if want := "http://localhost:" + strconv.Itoa(port); len(opened) != 1 || opened[0] != want {
		t.Errorf("the second start opened %q, want only %s", opened, want)
	}
}

func TestAddresses(t *testing.T) {
	for host, want := range map[string]string{
		"127.0.0.1":    "http://localhost:7666",
		"0.0.0.0":      "http://localhost:7666",
		"192.168.1.20": "http://192.168.1.20:7666",
	} {
		local, network := addresses(&net.TCPAddr{IP: net.ParseIP(host), Port: 7666})
		if local != want {
			t.Errorf("%s: got %s, want %s", host, local, want)
		}
		if host != "0.0.0.0" && network != nil {
			t.Errorf("%s: got the addresses %q for a phone", host, network)
		}
	}
}

func TestStartOnThePortOfAnotherProgram(t *testing.T) {
	other := httptest.NewServer(http.NotFoundHandler())
	defer other.Close()
	o := Options{Host: LocalHost, Port: portOf(t, other.URL), DB: filepath.Join(t.TempDir(), "roomplan.db"), NoOpen: true}
	err := Start(io.Discard, o)
	if err == nil || !strings.Contains(err.Error(), "--port") {
		t.Errorf("got %v", err)
	}
}
