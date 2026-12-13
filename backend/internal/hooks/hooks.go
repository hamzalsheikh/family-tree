package hooks

import "github.com/pocketbase/pocketbase"

// Register wires PocketBase record lifecycle hooks.
func Register(app *pocketbase.PocketBase) {
	// Record hooks (e.g., auto-creating user profiles on signup) will be added in the next commit.
	_ = app
}
