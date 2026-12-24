package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// UnsupportedArgs reports property names a menu does not accept on this device.
type UnsupportedArgs struct {
	Menu     string
	Verb     string
	Rejected []string
	Accepted []string
	Board    string
	Version  string
}

func (e *UnsupportedArgs) Error() string {
	attrs := make([]string, len(e.Rejected))
	for i, r := range e.Rejected {
		attrs[i] = fmt.Sprintf("%s (%q)", attrName(r), r)
	}
	where := "this device"
	if e.Board != "" {
		where = e.Board
		if e.Version != "" {
			where += ", RouterOS " + e.Version
		}
	}
	msg := fmt.Sprintf("%s does not accept %s on %s.", where, strings.Join(attrs, ", "), e.Menu)
	return msg + " The menu accepts: " + strings.Join(e.Accepted, ", ")
}

// MenuArgs lists the property names menuPath accepts for verb ("set"/"add").
// nil means the device could not be asked, not that it accepts nothing.
func (c *Client) MenuArgs(ctx context.Context, menuPath, verb string) map[string]bool {
	return c.cachedNames(menuPath+"|"+verb, func() (map[string]bool, error) {
		return c.inspectNames(ctx, Object{
			"request": "child", "path": consolePath(menuPath, verb), "as-value": "yes",
		}, func(r Object) string {
			if r["node-type"] != "arg" || r["type"] != "child" || r["name"] == "numbers" {
				return ""
			}
			return r["name"]
		})
	})
}

var propertyNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9.\-]*$`)

// Unsettable lists the properties menuPath's unset command can clear, or nil
// when the menu has no such command or the device could not be asked.
func (c *Client) Unsettable(ctx context.Context, menuPath string) map[string]bool {
	menuPath = c.devicePath(ctx, menuPath)
	return c.cachedNames(menuPath+"|unset", func() (map[string]bool, error) {
		return c.inspectNames(ctx, Object{
			"request": "completion", "input": "/" + strings.Trim(menuPath, "/") + "/unset value-name=", "as-value": "yes",
		}, func(r Object) string {
			if !propertyNameRe.MatchString(r["completion"]) {
				return ""
			}
			return r["completion"]
		})
	})
}

func consolePath(menuPath string, rest ...string) string {
	return strings.Join(append(strings.Split(strings.Trim(menuPath, "/"), "/"), rest...), ",")
}

func (c *Client) cachedNames(key string, fetch func() (map[string]bool, error)) map[string]bool {
	c.capMu.Lock()
	got, ok := c.capCache[key]
	c.capMu.Unlock()
	if ok {
		return got
	}
	names, err := fetch()
	if err != nil && !isRefusal(err) {
		return nil
	}
	c.capMu.Lock()
	defer c.capMu.Unlock()
	if c.capCache == nil {
		c.capCache = map[string]map[string]bool{}
	}
	c.capCache[key] = names
	return names
}

func isRefusal(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.StatusCode >= 400 && ae.StatusCode < 500
}

func (c *Client) inspectNames(ctx context.Context, body Object, pick func(Object) string) (map[string]bool, error) {
	raw, err := c.request(ctx, http.MethodPost, c.rel("console/inspect").String(), body)
	if err != nil {
		return nil, err
	}
	rows, err := decodeList(raw)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, r := range rows {
		if n := pick(r); n != "" {
			names[n] = true
		}
	}
	if len(names) == 0 {
		return nil, nil
	}
	return names, nil
}

func (c *Client) device(ctx context.Context) Device {
	c.capMu.Lock()
	d, done := c.dev, c.devDone
	c.capMu.Unlock()
	if done {
		return d
	}
	obj, err := c.SystemResource(ctx)
	if err != nil && !isRefusal(err) {
		return Device{Version: c.cfg.ROSVersion}
	}
	d = Device{Board: obj["board-name"], Version: obj["version"]}
	if c.cfg.ROSVersion != "" {
		d.Version = c.cfg.ROSVersion
	}
	c.capMu.Lock()
	defer c.capMu.Unlock()
	c.dev, c.devDone = d, true
	return d
}

func (c *Client) devicePath(ctx context.Context, menuPath string) string {
	rules := c.matrix.Paths[menuPath]
	if len(rules) == 0 {
		return menuPath
	}
	return pickWire(rules, menuPath, c.device(ctx))
}

// prepareWrite renames menuPath and body to what the device calls them and
// refuses properties the device says it does not have.
func (c *Client) prepareWrite(ctx context.Context, menuPath, verb string, body Object) (string, Object, error) {
	wirePath := c.devicePath(ctx, menuPath)
	if len(body) == 0 {
		return wirePath, body, nil
	}
	args := c.MenuArgs(ctx, wirePath, verb)
	props := c.matrix.Menus[menuPath]
	from := map[string]string{}
	if props != nil {
		var err error
		if body, from, err = toWire(props, c.device(ctx), args, body); err != nil {
			return "", nil, err
		}
	}
	if args == nil {
		return wirePath, body, nil
	}
	var rejected []string
	for k := range body {
		if args[k] {
			continue
		}
		if orig, ok := from[k]; ok {
			k = orig
		}
		rejected = append(rejected, k)
	}
	if len(rejected) == 0 {
		return wirePath, body, nil
	}
	return "", nil, c.unsupported(ctx, menuPath, verb, rejected, args)
}

func (c *Client) unsupported(ctx context.Context, menuPath, verb string, rejected []string, args map[string]bool) error {
	d := c.device(ctx)
	e := &UnsupportedArgs{Menu: menuPath, Verb: verb, Rejected: rejected, Board: d.Board, Version: d.Version}
	sort.Strings(e.Rejected)
	for a := range args {
		e.Accepted = append(e.Accepted, a)
	}
	sort.Strings(e.Accepted)
	return e
}

func (c *Client) translateRows(ctx context.Context, menuPath string, rows []Object) {
	props := c.matrix.Menus[menuPath]
	if props == nil || len(rows) == 0 {
		return
	}
	d := c.device(ctx)
	for _, r := range rows {
		fromWire(props, d, r)
	}
}

func (c *Client) translateQuery(ctx context.Context, menuPath string, q *Query) {
	props := c.matrix.Menus[menuPath]
	if props == nil || (len(q.Filters) == 0 && len(q.Proplist) == 0) {
		return
	}
	d := c.device(ctx)
	filters := make(map[string]string, len(q.Filters))
	for k, v := range q.Filters {
		filters[pickWire(props[k], k, d)] = v
	}
	q.Filters = filters
	for i, p := range q.Proplist {
		q.Proplist[i] = pickWire(props[p], p, d)
	}
}
