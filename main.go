package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

type queryResult struct {
	List     string `json:"list"`
	Listed   bool   `json:"listed"`
	Response string `json:"response,omitempty"`
	Error    string `json:"error,omitempty"`
}

type checkResponse struct {
	IP      string        `json:"ip"`
	Listed  bool          `json:"listed"`
	Results []queryResult `json:"results"`
}

var defaultBlacklists = []string{
	"zen.spamhaus.org",
	"bl.spamcop.net",
	"dnsbl.sorbs.net",
	"b.barracudacentral.org",
}

func main() {
	blacklists := loadBlacklists()
	http.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) {
		handleCheck(w, r, blacklists)
	})

	addr := ":" + port()
	log.Printf("listening on %s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func handleCheck(w http.ResponseWriter, r *http.Request, blacklists []string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ipParam := r.URL.Query().Get("ip")
	if ipParam == "" {
		http.Error(w, "missing ip parameter", http.StatusBadRequest)
		return
	}

	ip := net.ParseIP(ipParam)
	if ip == nil || ip.To4() == nil {
		http.Error(w, "invalid IPv4 address", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	reversedIP := reverseIPv4(ip)
	results := make([]queryResult, 0, len(blacklists))
	var listed bool

	for _, bl := range blacklists {
		result := queryDNSBL(ctx, reversedIP, bl)
		if result.Listed {
			listed = true
		}
		results = append(results, result)
	}

	response := checkResponse{
		IP:      ip.String(),
		Listed:  listed,
		Results: results,
	}

	body, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}

	status := http.StatusOK
	if listed {
		status = http.StatusFound
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func queryDNSBL(ctx context.Context, reversedIP, blacklist string) queryResult {
	host := fmt.Sprintf("%s.%s", reversedIP, blacklist)
	ips, err := net.DefaultResolver.LookupHost(ctx, host)
	if err != nil {
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return queryResult{List: blacklist, Listed: false}
		}
		return queryResult{List: blacklist, Listed: false, Error: err.Error()}
	}
	return queryResult{List: blacklist, Listed: true, Response: strings.Join(ips, ",")}
}

func reverseIPv4(ip net.IP) string {
	parts := []string{}
	for i := len(ip.To4()) - 1; i >= 0; i-- {
		parts = append(parts, fmt.Sprintf("%d", ip[i]))
	}
	return strings.Join(parts, ".")
}

func loadBlacklists() []string {
	raw := os.Getenv("BLACKLISTS")
	if raw == "" {
		return defaultBlacklists
	}

	fields := strings.Split(raw, ",")
	var lists []string
	for _, f := range fields {
		entry := strings.TrimSpace(f)
		if entry != "" {
			lists = append(lists, entry)
		}
	}

	if len(lists) == 0 {
		return defaultBlacklists
	}
	return lists
}

func port() string {
	p := os.Getenv("PORT")
	if p == "" {
		return "8080"
	}
	return p
}
