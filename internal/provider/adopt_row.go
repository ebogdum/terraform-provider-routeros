package provider

import (
	"context"
	"fmt"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

// adoptRow configures the row named in body. It is for menus whose rows
// RouterOS creates itself, so there is nothing to add.
func adoptRow(ctx context.Context, c *client.Client, menu string, body client.Object) (client.Object, error) {
	name := body["name"]
	if name == "" {
		return nil, fmt.Errorf("RouterOS creates the rows of %s itself; import the one to manage", menu)
	}
	rows, err := c.List(ctx, menu)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row["name"] != name {
			continue
		}
		delete(body, "name")
		return c.Set(ctx, menu, row[".id"], body)
	}
	return nil, fmt.Errorf("%s has no row named %q on this device, and rows cannot be added", menu, name)
}
