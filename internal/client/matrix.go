package client

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
)

//go:embed matrix.json
var matrixJSON []byte

// matrixRule says what a property is called on some boards or RouterOS versions.
type matrixRule struct {
	Boards   []string `json:"boards"`
	Versions string   `json:"versions"`
	Wire     string   `json:"wire"`
}

type deviceMatrix struct {
	Paths map[string][]matrixRule            `json:"paths"`
	Menus map[string]map[string][]matrixRule `json:"menus"`
}

// Device identifies what a name has to be resolved for.
type Device struct {
	Board   string
	Version string
}

var loadMatrix = sync.OnceValues(func() (deviceMatrix, error) {
	return parseMatrix(matrixJSON)
})

func parseMatrix(raw []byte) (deviceMatrix, error) {
	var m deviceMatrix
	if err := json.Unmarshal(raw, &m); err != nil {
		return deviceMatrix{}, fmt.Errorf("routeros: device matrix: %w", err)
	}
	for menu, rules := range m.Paths {
		if err := checkRules(rules); err != nil {
			return deviceMatrix{}, fmt.Errorf("routeros: device matrix %s: %w", menu, err)
		}
	}
	for menu, props := range m.Menus {
		for prop, rules := range props {
			if err := checkRules(rules); err != nil {
				return deviceMatrix{}, fmt.Errorf("routeros: device matrix %s.%s: %w", menu, prop, err)
			}
		}
	}
	return m, nil
}

func checkRules(rules []matrixRule) error {
	for _, r := range rules {
		if _, err := versionMatches(r.Versions, "7.1"); err != nil {
			return err
		}
		for _, b := range r.Boards {
			if _, err := path.Match(b, ""); err != nil {
				return fmt.Errorf("board pattern %q: %w", b, err)
			}
		}
		if r.Wire == "" {
			return fmt.Errorf("rule has no wire name")
		}
	}
	return nil
}

func (r matrixRule) matches(d Device) bool {
	if ok, err := versionMatches(r.Versions, d.Version); err != nil || !ok {
		return false
	}
	if len(r.Boards) == 0 {
		return true
	}
	for _, b := range r.Boards {
		if ok, err := path.Match(b, d.Board); err == nil && ok {
			return true
		}
	}
	return false
}

func pickWire(rules []matrixRule, name string, d Device) string {
	for _, r := range rules {
		if r.Wire != "" && r.matches(d) {
			return r.Wire
		}
	}
	return name
}

func aliases(rules []matrixRule, name string) []string {
	out := []string{name}
	for _, r := range rules {
		if r.Wire != "" {
			out = append(out, r.Wire)
		}
	}
	return out
}

// wireName resolves prop for d. When the device has listed its arguments and
// does not know the expected name, any other known spelling it does list wins.
func wireName(rules []matrixRule, prop string, d Device, args map[string]bool) string {
	want := pickWire(rules, prop, d)
	if args == nil || args[want] {
		return want
	}
	for _, a := range aliases(rules, prop) {
		if args[a] {
			return a
		}
	}
	return want
}

// toWire renames body's properties to what d calls them.
func toWire(props map[string][]matrixRule, d Device, args map[string]bool, body Object) (Object, map[string]string, error) {
	keys := make([]string, 0, len(body))
	for k := range body {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make(Object, len(body))
	from := make(map[string]string, len(body))
	for _, k := range keys {
		w := wireName(props[k], k, d, args)
		if prev, taken := from[w]; taken && out[w] != body[k] {
			return nil, nil, fmt.Errorf("routeros: %s and %s are both %q on this device and have different values; set only one",
				attrName(prev), attrName(k), w)
		}
		out[w] = body[k]
		from[w] = k
	}
	return out, from, nil
}

// fromWire adds the provider's name for every property d reports differently.
func fromWire(props map[string][]matrixRule, d Device, row Object) {
	found := Object{}
	for prop, rules := range props {
		if _, ok := row[prop]; ok {
			continue
		}
		if v, ok := row[pickWire(rules, prop, d)]; ok {
			found[prop] = v
			continue
		}
		for _, a := range aliases(rules, prop) {
			if v, ok := row[a]; ok {
				found[prop] = v
				break
			}
		}
	}
	for k, v := range found {
		row[k] = v
	}
}

func attrName(prop string) string {
	return strings.NewReplacer("-", "_", ".", "_").Replace(prop)
}
