// Package schemautil -- lockout_guards.go
//
// Additional lockout guards beyond firewall (see lockout_guard.go).
// Each guard refuses an operation that would obviously sever management
// access unless the resource was applied with `lockout_ack = true`.
package schemautil

import (
	"errors"
	"maps"
	"net"
	"strings"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

// CheckWatchdogLockout refuses a /system/watchdog watch-address that can never
// be a valid ping target -- documentation (TEST-NET), loopback, link-local,
// unspecified, multicast or reserved space. RouterOS's ping watchdog reboots
// the board when the address is unreachable, so a bad watch-address
// reboot-loops the device off the network with no Terraform-side error. The
// caller passes the intended body; set acknowledged (lockout_ack=true) to
// override.
func CheckWatchdogLockout(body client.Object, acknowledged bool) error {
	if acknowledged {
		return nil
	}
	addr := strings.TrimSpace(body["watch-address"])
	if addr == "" || strings.EqualFold(addr, "none") {
		return nil
	}
	ip := net.ParseIP(addr)
	if ip == nil {
		return nil // not an IP literal (e.g. a name); nothing to judge here
	}
	unroutable := ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified()
	// RFC 5737 documentation ranges + RFC 6598/reserved that never answer pings.
	for _, cidr := range []string{"192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4"} {
		_, n, _ := net.ParseCIDR(cidr)
		if n != nil && n.Contains(ip) {
			unroutable = true
			break
		}
	}
	if !unroutable {
		return nil
	}
	return errors.New("refusing /system/watchdog watch-address=" + addr +
		": this address cannot answer pings, so RouterOS's ping watchdog will " +
		"reboot-loop the device off the network. Use a reachable address, `none`, " +
		"or set lockout_ack=true to override")
}

// CheckUserLockout refuses to delete, disable or demote a user when that leaves
// no other enabled member of the "full" group, or when it is the account this
// provider signs in with. A nil change means deletion.
func CheckUserLockout(users []client.Object, id string, change client.Object, self string, acknowledged bool) error {
	if acknowledged {
		return nil
	}
	var target client.Object
	others := 0
	for _, u := range users {
		if u[".id"] == id {
			target = u
			continue
		}
		if isAdmin(u) {
			others++
		}
	}
	if target == nil || !isAdmin(target) || (change != nil && isAdmin(overlay(target, change))) {
		return nil
	}
	if strings.EqualFold(target["name"], self) {
		return errors.New("refusing to remove administrator access from '" + target["name"] +
			"': this provider signs in with that account. Set lockout_ack=true to override.")
	}
	if others > 0 {
		return nil
	}
	return errors.New("refusing to remove administrator access from '" + target["name"] +
		"': no other enabled user is in the full group. Set lockout_ack=true to override.")
}

func isAdmin(u client.Object) bool {
	return strings.EqualFold(u["group"], "full") && !isYes(u["disabled"])
}

func overlay(base, change client.Object) client.Object {
	out := client.Object{}
	maps.Copy(out, base)
	maps.Copy(out, change)
	return out
}

var essentialPolicies = []string{"read", "write", "policy", "password", "ssh", "winbox", "web", "api", "rest-api"}

// CheckUserGroupPolicyLockout refuses changes to the "full" group that take away
// a permission needed to sign in and manage the router. current is the policy
// the group has now, or "" when it is not known.
func CheckUserGroupPolicyLockout(name, current, next string, acknowledged bool) error {
	if acknowledged || !strings.EqualFold(name, "full") {
		return nil
	}
	had, keeps := grantedPolicies(current), grantedPolicies(next)
	var missing []string
	for _, p := range essentialPolicies {
		if keeps[p] || (current != "" && !had[p]) || (current == "" && p == "rest-api") {
			continue
		}
		missing = append(missing, p)
	}
	if len(missing) == 0 {
		return nil
	}
	return errors.New("refusing to take " + strings.Join(missing, ", ") +
		" away from the full group: you may be unable to sign in again. " +
		"Set lockout_ack=true to override.")
}

func grantedPolicies(policy string) map[string]bool {
	out := map[string]bool{}
	for _, p := range client.ParseList(strings.ToLower(policy)) {
		if !strings.HasPrefix(p, "!") {
			out[p] = true
		}
	}
	return out
}

var managementServices = map[string]bool{
	"winbox": true, "ssh": true, "api": true, "api-ssl": true,
	"www": true, "www-ssl": true, "telnet": true,
}

// CheckIPServiceLockout refuses to disable the last enabled management service.
//
// Caller supplies every service row as it will be after the change, since the
// test is global. Dynamic rows are skipped: RouterOS 7.24 lists each open
// session as a row that carries the service's name.
func CheckIPServiceLockout(services []client.Object, acknowledged bool) error {
	if acknowledged {
		return nil
	}
	for _, row := range services {
		if managementServices[strings.ToLower(row["name"])] && !isYes(row["disabled"]) && !isYes(row["dynamic"]) {
			return nil
		}
	}
	return errors.New("refusing to apply /ip/service: would disable every management " +
		"service (winbox/ssh/api/www/...); leave at least one enabled or set " +
		"lockout_ack=true to override")
}

// CheckMACServerLockout refuses an empty allowed-interface-list on /tool/mac-server
// or /tool/mac-server/mac-winbox-server (which would block MAC-Winbox recovery
// access when normal services are down).
func CheckMACServerLockout(menuPath string, body client.Object, acknowledged bool) error {
	if acknowledged {
		return nil
	}
	if menuPath != "/tool/mac-server" && menuPath != "/tool/mac-server/mac-winbox" &&
		menuPath != "/tool/mac-server/mac-winbox-server" {
		return nil
	}
	raw, ok := body["allowed-interface-list"]
	if !ok {
		return nil // field not part of this write; nothing to guard
	}
	allowed := strings.TrimSpace(raw)
	if allowed == "" || allowed == "none" {
		return errors.New("refusing to set /tool/mac-server allowed-interface-list to empty/none: " +
			"this disables MAC-Winbox recovery, leaving no out-of-band access if SSH/Winbox/web break; " +
			"set lockout_ack=true to override")
	}
	return nil
}
