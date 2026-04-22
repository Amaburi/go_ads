# Go Ads (Sinkhole DNS) 🛡️

A highly efficient, zero-dependency (other than the `miekg/dns` package) DNS Sinkhole built in Go. This CLI server acts as a local DNS proxy that intercepts network requests and blocks traffic to known malicious domains, trackers, and advertisements by leveraging the open-source StevenBlack hosts list.

## 🚀 Features

- **O(1) Time Complexity Lookups**: Utilizes a `map[string]struct{}` for instantaneous domain blacklisting lookups.
- **Ultra-Low Memory Footprint**: Instead of using booleans (`map[string]bool` which takes 1 byte per record), this project uses `struct{}` which consumes **0 bytes**, keeping RAM usage generally under 50MB even with hundreds of thousands of blocked domains.
- **UDP Protocol Handling**: Built on top of UDP Port 53, simulating how real DNS infrastructure works.
- **Upstream Forwarding**: Clean and unblocked domains are seamlessly forwarded to public DNS resolvers (e.g., Google DNS `8.8.8.8`) with correct message ID preservation.

## 🧠 System Architecture & Flowchart

The logic is straightforward. All DNS requests from your system flow through the proxy.

```mermaid
flowchart TD
    A[Operating System / Client] -->|DNS Query| B[Go Sinkhole :53]
    B --> C{Is Domain in Blocklist?}
    C -->|Yes| D[Scenario A: Blocked]
    D --> E[Return A Record: 0.0.0.0]
    E --> F[Client blocked from tracking/ads]
    
    C -->|No| G[Scenario B: Clean]
    G --> H[Forward to 8.8.8.8:53]
    H --> I[Google DNS Returns Actual IP]
    I --> J[Return Answer to Client]
```

## 🛠️ How it Works (I/O & Processing)

1. **Memory Initialization (Phase 2):**
   When the server boots up, it reads the `hosts.txt` file line-by-line using Go's `bufio.Scanner`. This is far more efficient than reading the entire file into memory at once. It ignores comments and extracts the domain names, formatting them into Fully Qualified Domain Names (FQDN) ending with a dot (e.g., `ads.example.com.`). These are inserted into the map.

2. **Socket Listener (Phase 3):**
   The application attaches to UDP port 53 (requires `sudo` privileges). It uses the `github.com/miekg/dns` package to abstract away the complex binary parsing of DNS packets, allowing us to interact with requests simply using Go structs.

3. **Routing and Filtering (Phase 4):**
   Every incoming DNS query checks the memory blocklist map. If a match is found, the proxy constructs a forged DNS response pointing the domain to `0.0.0.0` (a blackhole address). If no match is found, the proxy becomes a UDP client, forwards the request to `8.8.8.8`, and relays the response back to the original requestor, carefully maintaining the original Message ID so the operating system accepts the answer.

## 📊 Performance Metrics

- **Startup Time**: ~100-300ms to parse and load 150k+ domains.
- **RAM Usage**: ~30-50MB. Thanks to `map[string]struct{}` optimizations, keeping hundreds of thousands of domains in memory is completely viable on even the smallest hardware (e.g., Raspberry Pi Zero).
- **Latency**: Sub-millisecond for blocked domains. For allowed domains, it adds ~1-3ms overhead before forwarding to the upstream DNS.

## 🚦 Getting Started

1. **Install Dependencies:**
   ```bash
   go mod tidy
   ```

2. **Download the Blocklist:**
   ```bash
   curl -o hosts.txt https://raw.githubusercontent.com/StevenBlack/hosts/master/hosts
   ```

3. **Run the Server:**
   Since port 53 is a protected port on most operating systems, you need administrator/root privileges.
   - **Mac/Linux:**
     ```bash
     sudo go run main.go
     ```
   - **Windows:**
     Open Command Prompt or PowerShell **as Administrator** and run:
     ```cmd
     go run main.go
     ```

4. **Testing the Ad-Blocker Locally:**
   Open a new terminal and run a DNS lookup test to see if the domain is successfully blocked:
   - **Mac/Linux:**
     ```bash
     dig @127.0.0.1 -p 53 doubleclick.net
     ```
   - **Windows:**
     ```cmd
     nslookup doubleclick.net 127.0.0.1
     ```
   *You should see the answer resolving to `0.0.0.0`.*

5. **Using it System-Wide:**
   - **Mac:** Go to `System Settings` > `Network` > `Wi-Fi` > `Details...` > `DNS`, click the `+` button, and add `127.0.0.1`.
   - **Windows:** Go to `Settings` > `Network & Internet` > `Wi-Fi` (or Ethernet) > `Hardware properties`. Click `Edit` next to "DNS server assignment", change to **Manual**, turn on **IPv4**, and set the *Preferred DNS* to `127.0.0.1`.
   
   Browse the web and enjoy an ad-free experience!

## 🔮 Future Enhancements
- Introduce a `.yaml` configuration file for customizing upstream DNS and ports.
- Add an SQLite database to store daily blocking statistics.
- Build a lightweight Web Admin Dashboard to view metrics in real-time.
