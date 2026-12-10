package main

import (
	"fmt"
	"net"
	"strings"
)

// Simulated target gate check demonstrating the fix for issue #1140
func main() {
	testCases := []struct {
		host    string
		port    int
		taskID  string
		desc    string
	}{
		{"artex-egress-5", 3128, "5", "worker's own egress proxy (issue #1140)"},
		{"artex-egress-12", 3128, "12", "another task's egress proxy"},
		{"172.29.0.2", 3128, "5", "egress proxy IP address"},
		{"some-target.com", 80, "5", "actual target that needs approval"},
		{"127.0.0.1", 3128, "5", "runner (should be exempt)"},
		{"artex-worker-5", 22, "5", "worker container (should be exempt)"},
	}

	for _, tc := range testCases {
		exempted, reason := checkExemptions(tc.host, tc.port)
		if exempted {
			fmt.Printf("✓ %s:%d -> EXEMPTED: %s\n", tc.host, tc.port, reason)
		} else {
			fmt.Printf("→ %s:%d -> NEEDS APPROVAL: %s\n", tc.host, tc.port, reason)
		}
	}

	// Demonstrate RecordTargetAttempt for the egress proxy cases
	fmt.Println("\n--- RecordTargetAttempt results ---")
	for _, tc := range testCases {
		result := recordTargetAttempt(tc.host, tc.port, tc.taskID)
		fmt.Printf("  %s -> %s\n", tc.desc, result)
	}
}

// Convenience wrappers using the targetgate package logic
func checkExemptions(host string, port int) (bool, string) {
	// Runner exempt
	if host == "127.0.0.1" || host == "localhost" {
		return true, "runner exempt"
	}
	// Per-task egress proxy exempt (issue #1140 fix)
	if strings.HasPrefix(host, "artex-egress-") {
		return true, "per-task egress proxy exempt"
	}
	if ip := net.ParseIP(host); ip != nil && ip.Equal(net.ParseIP("172.29.0.2")) {
		return true, "per-task egress IP exempt"
	}
	// Panel exempt (would be checked elsewhere)
	return false, "not exempt"
}

func recordTargetAttempt(host string, port int, taskID string) string {
	if strings.HasPrefix(host, "artex-egress-") {
		return fmt.Sprintf("exempted: per-task egress proxy %s:%d (task %s)", host, port, taskID)
	}
	if ip := net.ParseIP(host); ip != nil && ip.Equal(net.ParseIP("172.29.0.2")) {
		return fmt.Sprintf("exempted: per-task egress IP %s:%d (task %s)", host, port, taskID)
	}
	return fmt.Sprintf("target attempt: %s:%d (task %s)", host, port, taskID)
}
