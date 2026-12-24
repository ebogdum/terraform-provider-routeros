package client

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"
)

func (c *Client) lockFor(menuPath string) *sync.Mutex {
	c.orderLocksMu.Lock()
	defer c.orderLocksMu.Unlock()
	if c.orderLocks == nil {
		c.orderLocks = map[string]*sync.Mutex{}
	}
	mu, ok := c.orderLocks[menuPath]
	if !ok {
		mu = &sync.Mutex{}
		c.orderLocks[menuPath] = mu
	}
	return mu
}

// ErrNoOrderedPeers means a rule could not be placed because no other rule with
// a position was created or changed in the same run.
var ErrNoOrderedPeers = errors.New("no other rule with a position was created or changed in this apply")

// PlaceOrdered moves thisID into the correct slot within menuPath relative to
// other Terraform-managed rules whose positions are recorded in the
// Registry's in-memory ordered-resources map.
//
// Algorithm:
//
//  1. Read the current chain order from the device (List returns rules in
//     applied order).
//  2. Intersect that with the snapshot of (id -> position) the Registry holds
//     for THIS (router, menuPath) -- only Terraform-managed rules count.
//  3. Sort managed rules by position; find the first managed rule whose
//     position is strictly greater than thisPosition.
//  4. /move thisID before that rule. If none exists, thisID stays at the end
//     of the managed section (RouterOS appends new rules naturally).
//
// Nothing is written into rule comments. Position lives only in TF state +
// the in-memory registry map.
func (c *Client) PlaceOrdered(ctx context.Context, menuPath, thisID string, thisPosition int64, snapshot map[string]int64) error {
	mu := c.lockFor(menuPath)
	mu.Lock()
	defer mu.Unlock()

	if snapshot == nil {
		snapshot = map[string]int64{}
	}
	// Ensure thisID is in the snapshot at thisPosition (caller may have
	// just registered it; defensive).
	snapshot[thisID] = thisPosition

	rows, err := c.List(ctx, menuPath)
	if err != nil {
		return err
	}
	// Build managed-rules list in CURRENT device order. RouterOS returns rows
	// in chain order top-to-bottom.
	type peer struct {
		id  string
		pos int64
	}
	var managedInDeviceOrder []peer
	for _, r := range rows {
		id := r[".id"]
		if pos, ok := snapshot[id]; ok {
			managedInDeviceOrder = append(managedInDeviceOrder, peer{id: id, pos: pos})
		}
	}
	// Compute desired order: sort managed by position (stable on equal positions).
	desired := make([]peer, len(managedInDeviceOrder))
	copy(desired, managedInDeviceOrder)
	sort.SliceStable(desired, func(i, j int) bool { return desired[i].pos < desired[j].pos })

	// A lone managed rule has no peer to sort against.
	if len(desired) < 2 {
		if len(rows) > 1 {
			return ErrNoOrderedPeers
		}
		return nil
	}

	// Find what should come AFTER thisID in the desired order.
	var destID, prevID string
	for i, p := range desired {
		if p.id != thisID {
			continue
		}
		if i > 0 {
			prevID = desired[i-1].id
		}
		if i+1 < len(desired) {
			destID = desired[i+1].id
		}
		break
	}

	// Skip the move if device order already has thisID directly before destID.
	for i, p := range managedInDeviceOrder {
		if p.id != thisID {
			continue
		}
		var have string
		if i+1 < len(managedInDeviceOrder) {
			have = managedInDeviceOrder[i+1].id
		}
		if have == destID {
			return nil
		}
		break
	}
	if destID != "" {
		return c.Move(ctx, menuPath, thisID, destID)
	}
	return c.moveAfter(ctx, menuPath, rows, thisID, prevID)
}

// moveAfter places thisID directly after anchorID, so a rule sorting last among
// managed rules stays put instead of jumping every unmanaged rule below it.
func (c *Client) moveAfter(ctx context.Context, menuPath string, rows []Object, thisID, anchorID string) error {
	anchor := -1
	for i, r := range rows {
		if r[".id"] == anchorID {
			anchor = i
			break
		}
	}
	if anchor < 0 {
		return nil
	}
	for _, r := range rows[anchor+1:] {
		if id := r[".id"]; id != thisID {
			return c.Move(ctx, menuPath, thisID, id)
		}
	}
	return c.MoveToEnd(ctx, menuPath, thisID)
}

// ArrangeInOrder moves the listed rows so that they appear in ids' order. Rows
// not listed keep their place relative to their neighbours.
func (c *Client) ArrangeInOrder(ctx context.Context, menuPath string, ids []string) error {
	for i, id := range ids {
		if slices.Contains(ids[:i], id) {
			return fmt.Errorf("routeros: %s: rule %s is listed twice", menuPath, id)
		}
	}
	mu := c.lockFor(menuPath)
	mu.Lock()
	defer mu.Unlock()
	current, err := c.OrderOf(ctx, menuPath, ids)
	if err != nil {
		return err
	}
	if len(current) != len(ids) {
		return fmt.Errorf("routeros: %s has only %d of the %d listed rules: %v", menuPath, len(current), len(ids), current)
	}
	for i := len(ids) - 2; i >= 0; i-- {
		at := slices.Index(current, ids[i])
		if at+1 < len(current) && current[at+1] == ids[i+1] {
			continue
		}
		if err := c.Move(ctx, menuPath, ids[i], ids[i+1]); err != nil {
			return err
		}
		current = slices.Delete(current, at, at+1)
		current = slices.Insert(current, slices.Index(current, ids[i+1]), ids[i])
	}
	return nil
}

// OrderOf returns the listed ids that exist, in the order the device has them.
func (c *Client) OrderOf(ctx context.Context, menuPath string, ids []string) ([]string, error) {
	rows, err := c.List(ctx, menuPath)
	if err != nil {
		return nil, err
	}
	return OrderIn(rows, ids), nil
}

// OrderIn returns the ids of the listed rows, in row order.
func OrderIn(rows []Object, ids []string) []string {
	out := []string{}
	for _, r := range rows {
		if slices.Contains(ids, r[".id"]) {
			out = append(out, r[".id"])
		}
	}
	return out
}

// StaticIDs returns the ids of all rows RouterOS did not create itself.
func StaticIDs(rows []Object) []string {
	out := []string{}
	for _, r := range rows {
		if dynamic, err := ParseBool(r["dynamic"]); err != nil || !dynamic {
			out = append(out, r[".id"])
		}
	}
	return out
}
