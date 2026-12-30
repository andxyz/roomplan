package server

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func checkHost(next http.Handler) http.Handler { // a web page can point its own name at this computer
	hostname, _ := os.Hostname()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !knownHost(r.Host, hostname) {
			http.Error(w, "Open Roomplan with the address that it shows in the Terminal window.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func knownHost(header, hostname string) bool {
	host := strings.ToLower((&url.URL{Host: header}).Hostname())
	hostname = strings.ToLower(hostname)
	short, _, _ := strings.Cut(hostname, ".")
	switch host {
	case "":
		return false
	case "localhost", hostname, short, short + ".local": // macOS answers to the .local name on the local network
		return true
	}
	return net.ParseIP(host) != nil
}
