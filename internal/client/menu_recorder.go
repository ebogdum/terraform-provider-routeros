package client

import "context"

type menuRecorderKey struct{}

// RecordMenu returns a context that notes the first menu read through it, so a
// caller can learn which menu a resource works on without a central table.
func RecordMenu(ctx context.Context, menu *string) context.Context {
	return context.WithValue(ctx, menuRecorderKey{}, menu)
}

func recordMenu(ctx context.Context, path string) {
	if menu, ok := ctx.Value(menuRecorderKey{}).(*string); ok && *menu == "" {
		*menu = path
	}
}
