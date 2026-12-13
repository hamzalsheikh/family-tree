package routes

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

type invitePersonSummary struct {
	ID             string `json:"id"`
	DisplayName    string `json:"display_name"`
	BirthDate      string `json:"birth_date,omitempty"`
	BirthPrecision string `json:"birth_precision,omitempty"`
	Claimed        bool   `json:"claimed"`
}

type joinTreeRequest struct {
	ClaimPersonID  string `json:"claim_person_id"`
	LinkToPersonID string `json:"link_to_person_id"`
	Relationship   string `json:"relationship"`
}

func handleGetInvite(e *core.RequestEvent) error {
	code := strings.TrimSpace(e.Request.PathValue("code"))
	if code == "" {
		return e.BadRequestError("invite code is required", nil)
	}

	tree, err := e.App.FindFirstRecordByFilter("trees", "invite_code = {:code}", dbx.Params{"code": code})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.NotFoundError("invite not found", err)
		}
		return e.InternalServerError("failed to look up invite", err)
	}

	alreadyMember := false
	if _, err := e.App.FindFirstRecordByFilter(
		"tree_memberships",
		"tree = {:tree} && user = {:user}",
		dbx.Params{"tree": tree.Id, "user": e.Auth.Id},
	); err == nil {
		alreadyMember = true
	}

	people, err := e.App.FindAllRecords("people", dbx.HashExp{"tree": tree.Id})
	if err != nil {
		return e.InternalServerError("failed to load tree people", err)
	}
	e.App.ExpandRecords(people, []string{"profile"}, nil)

	unclaimed := make([]invitePersonSummary, 0)
	existing := make([]invitePersonSummary, 0, len(people))

	for _, p := range people {
		summary := invitePersonSummary{
			ID:             p.Id,
			DisplayName:    p.GetString("display_name"),
			BirthDate:      p.GetString("birth_date"),
			BirthPrecision: p.GetString("birth_precision"),
			Claimed:        p.GetString("profile") != "",
		}
		if prof := p.ExpandedOne("profile"); prof != nil {
			summary.DisplayName = prof.GetString("display_name")
			summary.BirthDate = prof.GetString("birth_date")
			summary.BirthPrecision = prof.GetString("birth_precision")
		}
		existing = append(existing, summary)
		if !summary.Claimed {
			unclaimed = append(unclaimed, summary)
		}
	}

	return e.JSON(http.StatusOK, map[string]any{
		"tree": map[string]any{
			"id":          tree.Id,
			"name":        tree.GetString("name"),
			"invite_code": tree.GetString("invite_code"),
		},
		"already_member":         alreadyMember,
		"unclaimed_placeholders": unclaimed,
		"existing_people":        existing,
	})
}

func handleJoinInvite(e *core.RequestEvent) error {
	code := strings.TrimSpace(e.Request.PathValue("code"))
	if code == "" {
		return e.BadRequestError("invite code is required", nil)
	}

	var body joinTreeRequest
	if err := e.BindBody(&body); err != nil {
		return e.BadRequestError("invalid request body", err)
	}

	claimID := strings.TrimSpace(body.ClaimPersonID)
	linkID := strings.TrimSpace(body.LinkToPersonID)
	rel := strings.TrimSpace(body.Relationship)

	if (claimID == "" && linkID == "") || (claimID != "" && linkID != "") {
		return e.BadRequestError("provide either claim_person_id or link_to_person_id", nil)
	}
	if linkID != "" && rel != "parent" && rel != "partner" && rel != "child" {
		return e.BadRequestError("relationship must be one of parent, partner, or child", nil)
	}

	tree, err := e.App.FindFirstRecordByFilter("trees", "invite_code = {:code}", dbx.Params{"code": code})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.NotFoundError("invite not found", err)
		}
		return e.InternalServerError("failed to look up invite", err)
	}

	if _, err := e.App.FindFirstRecordByFilter(
		"tree_memberships",
		"tree = {:tree} && user = {:user}",
		dbx.Params{"tree": tree.Id, "user": e.Auth.Id},
	); err == nil {
		return e.Error(http.StatusConflict, "already a member of this tree", nil)
	}

	var membershipID, personID string

	err = e.App.RunInTransaction(func(txApp core.App) error {
		profile, err := findUserProfile(txApp, e.Auth.Id)
		if err != nil {
			return fmt.Errorf("find user profile: %w", err)
		}

		membershipsCol, err := txApp.FindCollectionByNameOrId("tree_memberships")
		if err != nil {
			return fmt.Errorf("find tree_memberships collection: %w", err)
		}
		membership := core.NewRecord(membershipsCol)
		membership.Set("tree", tree.Id)
		membership.Set("user", e.Auth.Id)
		membership.Set("role", "member")
		if err := txApp.Save(membership); err != nil {
			return fmt.Errorf("create membership: %w", err)
		}
		membershipID = membership.Id

		if claimID != "" {
			personID, err = claimPlaceholder(txApp, tree.Id, claimID, profile)
			return err
		}

		personID, err = createLinkedMemberNode(txApp, tree.Id, e.Auth.Id, profile, linkID, rel)
		return err
	})
	if err != nil {
		var reqErr *joinValidationError
		if errors.As(err, &reqErr) {
			return e.BadRequestError(reqErr.msg, nil)
		}
		return e.InternalServerError("failed to join tree", err)
	}

	return e.JSON(http.StatusCreated, map[string]any{
		"tree_id":       tree.Id,
		"membership_id": membershipID,
		"person_id":     personID,
	})
}

type joinValidationError struct {
	msg string
}

func (e *joinValidationError) Error() string { return e.msg }

func claimPlaceholder(app core.App, treeID, personID string, profile *core.Record) (string, error) {
	person, err := app.FindRecordById("people", personID)
	if err != nil || person.GetString("tree") != treeID {
		return "", &joinValidationError{msg: "placeholder not found in this tree"}
	}
	if person.GetString("profile") != "" {
		return "", &joinValidationError{msg: "person is already claimed"}
	}

	// Copy non-empty placeholder birth info into empty profile fields so nothing is lost on claim.
	profileUpdated := false
	if profile.GetString("birth_date") == "" && person.GetString("birth_date") != "" {
		profile.Set("birth_date", person.GetString("birth_date"))
		profile.Set("birth_precision", person.GetString("birth_precision"))
		profileUpdated = true
	}
	if profileUpdated {
		if err := app.Save(profile); err != nil {
			return "", fmt.Errorf("update profile from placeholder: %w", err)
		}
	}

	person.Set("profile", profile.Id)
	if err := app.Save(person); err != nil {
		return "", fmt.Errorf("claim placeholder: %w", err)
	}
	return person.Id, nil
}

func createLinkedMemberNode(app core.App, treeID, userID string, profile *core.Record, targetID, rel string) (string, error) {
	target, err := app.FindRecordById("people", targetID)
	if err != nil || target.GetString("tree") != treeID {
		return "", &joinValidationError{msg: "target person not found in this tree"}
	}

	peopleCol, err := app.FindCollectionByNameOrId("people")
	if err != nil {
		return "", fmt.Errorf("find people collection: %w", err)
	}
	unionsCol, err := app.FindCollectionByNameOrId("unions")
	if err != nil {
		return "", fmt.Errorf("find unions collection: %w", err)
	}
	unionChildrenCol, err := app.FindCollectionByNameOrId("union_children")
	if err != nil {
		return "", fmt.Errorf("find union_children collection: %w", err)
	}

	person := core.NewRecord(peopleCol)
	person.Set("tree", treeID)
	person.Set("profile", profile.Id)
	person.Set("display_name", profile.GetString("display_name"))
	person.Set("created_by", userID)
	if err := app.Save(person); err != nil {
		return "", fmt.Errorf("create member person node: %w", err)
	}

	switch rel {
	case "partner":
		u := core.NewRecord(unionsCol)
		u.Set("tree", treeID)
		u.Set("partner1", target.Id)
		u.Set("partner2", person.Id)
		if err := app.Save(u); err != nil {
			return "", fmt.Errorf("create partner union: %w", err)
		}

	case "child":
		// Attach the new member as a child of an existing union for target, or create a single-parent union.
		u, err := app.FindFirstRecordByFilter(
			"unions",
			"tree = {:tree} && (partner1 = {:p} || partner2 = {:p})",
			dbx.Params{"tree": treeID, "p": target.Id},
		)
		if err != nil {
			u = core.NewRecord(unionsCol)
			u.Set("tree", treeID)
			u.Set("partner1", target.Id)
			if err := app.Save(u); err != nil {
				return "", fmt.Errorf("create parent union: %w", err)
			}
		}
		uc := core.NewRecord(unionChildrenCol)
		uc.Set("tree", treeID)
		uc.Set("union", u.Id)
		uc.Set("child", person.Id)
		if err := app.Save(uc); err != nil {
			return "", fmt.Errorf("attach child to union: %w", err)
		}

	case "parent":
		// If target already has a single-parent union, fill partner2; otherwise create a new parent union.
		existingLink, err := app.FindFirstRecordByFilter(
			"union_children",
			"tree = {:tree} && child = {:child}",
			dbx.Params{"tree": treeID, "child": target.Id},
		)
		if err == nil {
			parentUnion, uErr := app.FindRecordById("unions", existingLink.GetString("union"))
			if uErr == nil && parentUnion.GetString("partner2") == "" {
				parentUnion.Set("partner2", person.Id)
				if err := app.Save(parentUnion); err != nil {
					return "", fmt.Errorf("set second parent on union: %w", err)
				}
				return person.Id, nil
			}
		}

		u := core.NewRecord(unionsCol)
		u.Set("tree", treeID)
		u.Set("partner1", person.Id)
		if err := app.Save(u); err != nil {
			return "", fmt.Errorf("create parent union: %w", err)
		}
		uc := core.NewRecord(unionChildrenCol)
		uc.Set("tree", treeID)
		uc.Set("union", u.Id)
		uc.Set("child", target.Id)
		if err := app.Save(uc); err != nil {
			return "", fmt.Errorf("attach child to parent union: %w", err)
		}
	}

	return person.Id, nil
}
