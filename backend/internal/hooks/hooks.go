package hooks

import (
	"errors"
	"fmt"
	"strings"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

// Register wires PocketBase record lifecycle hooks.
func Register(app *pocketbase.PocketBase) {
	// Auto-create a personal profile atomically when a new user signs up.
	app.OnRecordCreateExecute("users").BindFunc(func(e *core.RecordEvent) error {
		if err := e.Next(); err != nil {
			return err
		}

		profiles, err := e.App.FindCollectionByNameOrId("profiles")
		if err != nil {
			return fmt.Errorf("find profiles collection: %w", err)
		}

		displayName := strings.TrimSpace(e.Record.GetString("display_name"))
		if displayName == "" {
			email := e.Record.GetString("email")
			displayName, _, _ = strings.Cut(email, "@")
		}
		if displayName == "" {
			displayName = "Member"
		}

		profile := core.NewRecord(profiles)
		profile.Set("display_name", displayName)
		profile.Set("owner_user", e.Record.Id)

		if err := e.App.Save(profile); err != nil {
			return fmt.Errorf("create user profile: %w", err)
		}
		return nil
	})

	// Enforce that every portrait belongs to either a profile OR a person (never both or neither).
	app.OnRecordValidate("portraits").BindFunc(func(e *core.RecordEvent) error {
		hasProfile := e.Record.GetString("profile") != ""
		hasPerson := e.Record.GetString("person") != ""
		if hasProfile == hasPerson {
			return errors.New("portrait must set exactly one of profile or person")
		}
		return e.Next()
	})
}
