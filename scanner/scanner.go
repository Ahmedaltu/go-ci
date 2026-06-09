package scanner

import (
	"fmt"
	"net"
	"strconv"
	"time"
)

// Scan attempts a TCP dial on each port of host and returns the open ones.
func Scan(host string, ports []int, timeout time.Duration) []int {
	var open []int
	for _, port := range ports {
		addr := net.JoinHostPort(host, strconv.Itoa(port))
		conn, err := net.DialTimeout("tcp", addr, timeout)
		if err == nil {
			conn.Close()
			open = append(open, port)
		}
	}
	return open
}

// PortRange returns a slice of ints from from to to inclusive.
// Returns an error if from > to or either is outside 1–65535.
func PortRange(from, to int) ([]int, error) {
	if from < 1 || from > 65535 {
		return nil, fmt.Errorf("from port %d is out of range 1–65535", from)
	}
	if to < 1 || to > 65535 {
		return nil, fmt.Errorf("to port %d is out of range 1–65535", to)
	}
	if from > to {
		return nil, fmt.Errorf("from port %d is greater than to port %d", from, to)
	}
	ports := make([]int, 0, to-from+1)
	for p := from; p <= to; p++ {
		ports = append(ports, p)
	}
	return ports, nil
}
