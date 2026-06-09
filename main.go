package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Ahmedaltu/go-ci/scanner"
)

func main() {
	host := flag.String("host", "", "target host to scan")
	start := flag.Int("start", 0, "first port in range")
	end := flag.Int("end", 0, "last port in range")
	timeout := flag.Duration("timeout", 1*time.Second, "dial timeout per port")
	flag.Parse()

	if *host == "" {
		fmt.Fprintln(os.Stderr, "error: -host is required")
		flag.Usage()
		os.Exit(1)
	}

	ports, err := scanner.PortRange(*start, *end)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: invalid port range: %v\n", err)
		os.Exit(1)
	}

	open := scanner.Scan(*host, ports, *timeout)
	for _, p := range open {
		fmt.Println(p)
	}
}
