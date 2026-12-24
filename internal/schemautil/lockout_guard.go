// Package schemautil -- lockout_guard.go
//
// LockoutGuard refuses packet rules that would obviously sever management
// access to the router. It is checked before every create and update of the
// filter, raw, NAT and bridge filter rules.
//
// Rules flagged: an enabled rule that discards or redirects traffic towards or
// through the router and matches everything. A matcher that accepts any value,
// such as src-address=0.0.0.0/0, does not narrow a rule.
//
// The provider returns a hard error suggesting either an explicit
// `lockout_ack = true` override or adding a match clause.
package schemautil

import (
	"errors"
	"slices"
	"strings"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

var nonMatchers = map[string]bool{
	".id": true, "action": true, "chain": true, "comment": true, "disabled": true,
	"log": true, "log-prefix": true, "jump-target": true, "reject-with": true,
	"address-list": true, "address-list-timeout": true, "place-before": true,
	"to-addresses": true, "to-ports": true, "randomise-ports": true, "same-not-by-dst": true,
	"bytes": true, "packets": true, "dynamic": true, "invalid": true,
	"new-packet-mark": true, "new-priority": true, "passthrough": true,
}

type rulePolicy struct {
	chains  []string
	actions []string
}

var filterPolicy = rulePolicy{[]string{"input", "forward"}, []string{"drop", "reject", "tarpit"}}
var rawPolicy = rulePolicy{[]string{"prerouting"}, []string{"drop"}}
var natPolicy = rulePolicy{[]string{"dstnat"}, []string{"dst-nat", "redirect", "netmap"}}

var rulePolicies = map[string]rulePolicy{
	"/ip/firewall/filter":      filterPolicy,
	"/ipv6/firewall/filter":    filterPolicy,
	"/ip/firewall/raw":         rawPolicy,
	"/ipv6/firewall/raw":       rawPolicy,
	"/ip/firewall/nat":         natPolicy,
	"/ipv6/firewall/nat":       natPolicy,
	"/interface/bridge/filter": {[]string{"input", "forward"}, []string{"drop"}},
}

// CheckFirewallLockout returns an error if the given rule would cut off
// everything in a chain that carries management traffic.
//
// Pass acknowledged=true to bypass (corresponds to user-set `lockout_ack`).
func CheckFirewallLockout(menuPath string, body client.Object, acknowledged bool) error {
	policy, guarded := rulePolicies[menuPath]
	if acknowledged || !guarded || isYes(body["disabled"]) {
		return nil
	}
	chain := strings.ToLower(body["chain"])
	action := strings.ToLower(body["action"])
	if !slices.Contains(policy.chains, chain) || !slices.Contains(policy.actions, action) || narrows(body) {
		return nil
	}
	return errors.New("refusing a " + chain + "/" + action +
		" rule on " + menuPath + " that matches everything: this would sever management traffic. " +
		"Add a condition such as src-address, in-interface or protocol, " +
		"or set lockout_ack=true to override.")
}

func isYes(v string) bool {
	b, err := client.ParseBool(v)
	return err == nil && b
}

func narrows(body client.Object) bool {
	for k, v := range body {
		if !nonMatchers[k] && !matchesAnything(k, v) {
			return true
		}
	}
	return false
}

func matchesAnything(key, value string) bool {
	switch v := strings.ToLower(strings.TrimSpace(value)); v {
	case "", "0.0.0.0/0", "::/0":
		return true
	case "all":
		return key == "in-interface-list" || key == "out-interface-list" || key == "protocol"
	case "0-65535":
		return strings.HasSuffix(key, "port")
	default:
		return key == "connection-state" && hasEveryState(v)
	}
}

func hasEveryState(v string) bool {
	have := client.ParseList(v)
	for _, s := range []string{"established", "invalid", "new", "related", "untracked"} {
		if !slices.Contains(have, s) {
			return false
		}
	}
	return true
}
