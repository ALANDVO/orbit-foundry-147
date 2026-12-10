package targetgate

import (
	"fmt"
	"net"
	"strings"
)

// exemption represents a target gate exemption.
type exemption struct {
	Host      string
	Port      int
	Note      string
}

// isPerTaskEgressProxy checks if the given host:port is the per-task egress proxy.
// The per-task egress proxy naming convention is artex-egress-<task>:3128,
// and its task-network address is 172.29.0.2/32.
func isPerTaskEgressProxy(host string, port int) bool {
	// Check by name pattern: artex-egress-<number>
	if strings.HasPrefix(host, "artex-egress-") {
		// Extract the task number portion
		suffix := strings.TrimPrefix(host, "artex-egress-")
		// Verify it's a number (task IDs are numeric)
		if strings.Count(suffix, "-") == 0 && len(suffix) > 0 {
			// Could be just a number or number followed by alpha, check if mostly numeric
			if isMostlyNumeric(suffix) {
				return true
			}
		}
	}
	// Check by IP address: 172.29.0.2/32 (task network address)
	if ip := net.ParseIP(host); ip != nil {
		// 172.29.0.2 is the per-task egress proxy IP on the task network
		if ip.Equal(net.ParseIP("172.29.0.2")) {
			return true
		}
	}
	return false
}

func isMostlyNumeric(s string) bool {
	letterCount := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			letterCount++
		}
	}
	// Accept if at most 1 non-numeric character (allows for edge cases)
	return letterCount <= 1
}

// checkExemptions checks if a target request should be exempted.
// Exemptions include: runner, panel, and now per-task egress proxy.
func checkExemptions(host string, port int) bool {
	// Runner is always exempt (127.0.0.1 or localhost)
	if host == "127.0.0.1" || host == "localhost" {
		return true
	}

	// Panel is exempt (handled elsewhere in the panel process)

	// Per-task egress proxy is now exempt (issue #1140 fix)
	if isPerTaskEgressProxy(host, port) {
		return true
	}

	// Check for wildcard pattern artex-egress-*
	// This would match artex-egress-5, artex-egress-12, etc.
	if strings.HasPrefix(host, "artex-egress-") {
		// Could be a specific task proxy - exempt it
		return true
	}

	return false
}

// ApproveTarget checks if a target should be approved, considering exemptions.
func ApproveTarget(host string, port int) (bool, string) {
	// First check if this is an exempted target (per-task egress proxy)
	if checkExemptions(host, port) {
		return true, "exempted: per-task egress proxy"
	}

	// Default: target needs approval
	return false, "target requires approval"
}

// RecordTargetAttempt records a target access attempt, respecting exemptions.
// This is the key fix for issue #1140: per-task egress proxy should NOT be recorded
// as an unresolved target.
func RecordTargetAttempt(host string, port int, taskID string) string {
	// Check if this is the per-task egress proxy
	if isPerTaskEgressProxy(host, port) {
		// Record as "exempted" rather than "unresolved target"
		return fmt.Sprintf("exempted: per-task egress proxy %s:%d (task %s)", host, port, taskID)
	}

	// For non-exempt targets, record the normal attempt
	return fmt.Sprintf("target attempt: %s:%d (task %s)", host, port, taskID)
}
