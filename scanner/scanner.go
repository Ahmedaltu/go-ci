package scanner

import (
	"fmt"
	"net"
	"strconv"
	"time"
)

// Scan attempts a TCP dial on each port of host and returns the open ones.
func Scan(host string, ports []int, timeout time.Duration) []int {
	// open holds every port that accepted a connection.
	var open []int

	for _, port := range ports {
		// Build the address string, e.g. "192.168.1.1:80".
		// JoinHostPort handles IPv6 brackets automatically.
		addr := net.JoinHostPort(host, strconv.Itoa(port))

		// Try to open a TCP connection within the given timeout.
		// If it succeeds, the port is open.
		conn, err := net.DialTimeout("tcp", addr, timeout)
		if err == nil {
			// Close the connection immediately — we only needed to know it's open.
			conn.Close()
			open = append(open, port)
		}
		// If err != nil the port is closed, filtered, or unreachable — skip it.
	}

	return open
}

// PortRange returns a slice of ints from from to to inclusive.
// Returns an error if from > to or either is outside 1–65535.
func PortRange(from, to int) ([]int, error) {
	// Valid TCP ports are 1–65535. Reject anything outside that range.
	if from < 1 || from > 65535 {
		return nil, fmt.Errorf("from port %d is out of range 1–65535", from)
	}
	if to < 1 || to > 65535 {
		return nil, fmt.Errorf("to port %d is out of range 1–65535", to)
	}

	// The start of the range must not exceed the end.
	if from > to {
		return nil, fmt.Errorf("from port %d is greater than to port %d", from, to)
	}

	// Pre-allocate the slice with the exact capacity needed to avoid reallocations.
	ports := make([]int, 0, to-from+1)
	for p := from; p <= to; p++ {
		ports = append(ports, p)
	}
	return ports, nil
}
