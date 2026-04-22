package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/miekg/dns"
)

var blocklist = make(map[string]struct{})

// Configuration
const (
	upstreamDNS = "8.8.8.8:53"
	listenAddr  = ":53" // changed to 53 for production, as per Fase 5
	hostsFile   = "hosts.txt"
)

func main() {
	fmt.Println("🚀 Initializing Go Ads (Sinkhole)...")

	// Phase 2: Load Blocklist
	loadBlocklist()
	fmt.Printf("✅ Loaded %d domains into memory.\n", len(blocklist))

	// Phase 3 & 4: Start UDP Server
	dns.HandleFunc(".", handleRequest)
	
	server := &dns.Server{Addr: listenAddr, Net: "udp"}
	
	fmt.Printf("📡 Listening for DNS queries on UDP %s\n", listenAddr)
	fmt.Println("   Note: Port 53 requires sudo privileges. Run with: sudo go run main.go")
	
	err := server.ListenAndServe()
	if err != nil {
		log.Fatalf("❌ Failed to start server: %s\n", err.Error())
	}
}

func loadBlocklist() {
	file, err := os.Open(hostsFile)
	if err != nil {
		log.Fatalf("❌ Could not open %s. Did you download the StevenBlack hosts file?\nError: %v", hostsFile, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		// Ignore comments and empty lines
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse the hosts file format (e.g., "0.0.0.0 example.com")
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			// Check if it's a blocklist entry mapping to 0.0.0.0 or 127.0.0.1
			if parts[0] == "0.0.0.0" || parts[0] == "127.0.0.1" {
				domain := parts[1]
				// Filter out basic entries
				if domain == "0.0.0.0" || domain == "localhost" || domain == "localhost.localdomain" || domain == "broadcasthost" || domain == "local" {
					continue
				}
				// miekg/dns uses Fully Qualified Domain Names (FQDN) ending with a dot
				fqdn := dns.Fqdn(domain)
				blocklist[fqdn] = struct{}{}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("❌ Error reading %s: %v", hostsFile, err)
	}
}

func handleRequest(w dns.ResponseWriter, r *dns.Msg) {
	m := new(dns.Msg)
	m.SetReply(r)
	m.Compress = false

	// Handle standard queries
	if r.Opcode == dns.OpcodeQuery {
		for _, q := range m.Question {
			domain := q.Name

			// Phase 4: Blocklist Check
			if _, exists := blocklist[domain]; exists {
				// Scenario A: Ad Found!
				fmt.Printf("🚫 BLOCKED: %s\n", domain)

				// Create an A record pointing to 0.0.0.0
				rr, err := dns.NewRR(fmt.Sprintf("%s A 0.0.0.0", domain))
				if err == nil {
					m.Answer = append(m.Answer, rr)
				}
			} else {
				// Scenario B: Clean Domain (Forward to Upstream)
				// fmt.Printf("✅ ALLOWED: %s\n", domain)
				forwardRequest(w, r, m)
				return // Early return since forwardRequest handles writing the response
			}
		}
	}

	w.WriteMsg(m)
}

func forwardRequest(w dns.ResponseWriter, r *dns.Msg, m *dns.Msg) {
	c := new(dns.Client)
	c.Net = "udp"
	c.Timeout = 2 * time.Second

	// Forward to 8.8.8.8
	in, _, err := c.Exchange(r, upstreamDNS)
	if err != nil {
		// If upstream fails, return a Server Failure
		fmt.Printf("⚠️ Upstream lookup failed for %s: %v\n", r.Question[0].Name, err)
		m.SetRcode(r, dns.RcodeServerFailure)
		w.WriteMsg(m)
		return
	}

	// Important: We must keep the original message ID so the client accepts it
	in.Id = r.Id
	w.WriteMsg(in)
}
