package hooks

import (
	"errors"
	"fmt"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

// Register wires PocketBase record lifecycle hooks.
func Register(app core.App) {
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

	// Always set uploaded_by to the authenticated caller on client portrait uploads.
	app.OnRecordCreateRequest("portraits").BindFunc(func(e *core.RecordRequestEvent) error {
		if e.Auth != nil && !e.Auth.IsSuperuser() {
			e.Record.Set("uploaded_by", e.Auth.Id)
		}
		return e.Next()
	})

	// Prevent direct client updates from mutating people.profile or people.tree (claiming goes through /join).
	app.OnRecordUpdateRequest("people").BindFunc(func(e *core.RecordRequestEvent) error {
		if e.Auth != nil && !e.Auth.IsSuperuser() {
			orig := e.Record.Original()
			if e.Record.GetString("profile") != orig.GetString("profile") {
				return e.ForbiddenError("cannot modify profile directly", nil)
			}
			if e.Record.GetString("tree") != orig.GetString("tree") {
				return e.ForbiddenError("cannot move person to another tree", nil)
			}
		}
		return e.Next()
	})

	// Enforce same-tree integrity on unions.
	app.OnRecordValidate("unions").BindFunc(func(e *core.RecordEvent) error {
		treeID := e.Record.GetString("tree")
		p1ID := e.Record.GetString("partner1")
		p2ID := e.Record.GetString("partner2")

		if p1ID != "" && p1ID == p2ID {
			return errors.New("union partners must be distinct people")
		}

		p1, err := e.App.FindRecordById("people", p1ID)
		if err != nil || p1.GetString("tree") != treeID {
			return errors.New("partner1 must belong to the same tree as the union")
		}
		if p2ID != "" {
			p2, err := e.App.FindRecordById("people", p2ID)
			if err != nil || p2.GetString("tree") != treeID {
				return errors.New("partner2 must belong to the same tree as the union")
			}
		}
		return e.Next()
	})

	// Enforce same-tree integrity on union_children.
	app.OnRecordValidate("union_children").BindFunc(func(e *core.RecordEvent) error {
		treeID := e.Record.GetString("tree")

		u, err := e.App.FindRecordById("unions", e.Record.GetString("union"))
		if err != nil || u.GetString("tree") != treeID {
			return errors.New("union must belong to the same tree")
		}

		child, err := e.App.FindRecordById("people", e.Record.GetString("child"))
		if err != nil || child.GetString("tree") != treeID {
			return errors.New("child must belong to the same tree")
		}
		return e.Next()
	})
}
