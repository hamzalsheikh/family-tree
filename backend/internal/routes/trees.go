package routes

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

type createTreeRequest struct {
	Name string `json:"name"`
}

func handleCreateTree(e *core.RequestEvent) error {
	var body createTreeRequest
	if err := e.BindBody(&body); err != nil {
		return e.BadRequestError("invalid request body", err)
	}

	name := strings.TrimSpace(body.Name)
	if name == "" {
		return e.BadRequestError("tree name is required", nil)
	}

	inviteCode, err := generateInviteCode()
	if err != nil {
		return e.InternalServerError("failed to generate invite code", err)
	}

	var treeRec, membershipRec, personRec *core.Record

	err = e.App.RunInTransaction(func(txApp core.App) error {
		profile, err := findUserProfile(txApp, e.Auth.Id)
		if err != nil {
			return fmt.Errorf("find user profile: %w", err)
		}

		treesCol, err := txApp.FindCollectionByNameOrId("trees")
		if err != nil {
			return fmt.Errorf("find trees collection: %w", err)
		}
		membershipsCol, err := txApp.FindCollectionByNameOrId("tree_memberships")
		if err != nil {
			return fmt.Errorf("find tree_memberships collection: %w", err)
		}
		peopleCol, err := txApp.FindCollectionByNameOrId("people")
		if err != nil {
			return fmt.Errorf("find people collection: %w", err)
		}

		treeRec = core.NewRecord(treesCol)
		treeRec.Set("name", name)
		treeRec.Set("invite_code", inviteCode)
		treeRec.Set("created_by", e.Auth.Id)
		if err := txApp.Save(treeRec); err != nil {
			return fmt.Errorf("create tree: %w", err)
		}

		membershipRec = core.NewRecord(membershipsCol)
		membershipRec.Set("tree", treeRec.Id)
		membershipRec.Set("user", e.Auth.Id)
		membershipRec.Set("role", "owner")
		if err := txApp.Save(membershipRec); err != nil {
			return fmt.Errorf("create owner membership: %w", err)
		}

		personRec = core.NewRecord(peopleCol)
		personRec.Set("tree", treeRec.Id)
		personRec.Set("profile", profile.Id)
		personRec.Set("display_name", profile.GetString("display_name"))
		personRec.Set("created_by", e.Auth.Id)
		if err := txApp.Save(personRec); err != nil {
			return fmt.Errorf("create owner person node: %w", err)
		}

		return nil
	})
	if err != nil {
		return e.InternalServerError("failed to create tree", err)
	}

	return e.JSON(http.StatusCreated, map[string]any{
		"tree": map[string]any{
			"id":          treeRec.Id,
			"name":        treeRec.GetString("name"),
			"invite_code": treeRec.GetString("invite_code"),
		},
		"membership_id": membershipRec.Id,
		"person_id":     personRec.Id,
	})
}

func generateInviteCode() (string, error) {
	buf := make([]byte, 9)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func findUserProfile(app core.App, userID string) (*core.Record, error) {
	return app.FindFirstRecordByFilter(
		"profiles",
		"owner_user = {:userId}",
		dbx.Params{"userId": userID},
	)
}
