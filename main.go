package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Ahmedaltu/go-ci/scanner"
)

func main() {
	// Define CLI flags. Each returns a pointer to the parsed value.
	host := flag.String("host", "", "target host to scan")
	start := flag.Int("start", 0, "first port in range")
	end := flag.Int("end", 0, "last port in range")
	timeout := flag.Duration("timeout", 1*time.Second, "dial timeout per port")

	// Read the actual values the user typed on the command line.
	flag.Parse()

	// -host is mandatory; exit early with a clear message if missing.
	if *host == "" {
		fmt.Fprintln(os.Stderr, "error: -host is required")
		flag.Usage()
		os.Exit(1)
	}

	// Build the list of ports to scan, e.g. [80 81 82 ... 1024].
	// PortRange returns an error if the range is reversed or out of 1–65535.
	ports, err := scanner.PortRange(*start, *end)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: invalid port range: %v\n", err)
		os.Exit(1)
	}

	// Attempt a TCP connection on every port in the list.
	// Scan returns only the ports that accepted the connection.
	open := scanner.Scan(*host, ports, *timeout)

	// Print each open port on its own line.
	for _, p := range open {
		fmt.Println(p)
	}
}
