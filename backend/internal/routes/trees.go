package routes

import (
	"cmp"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"slices"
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

type graphPerson struct {
	ID             string `json:"id"`
	ProfileID      string `json:"profile_id,omitempty"`
	Claimed        bool   `json:"claimed"`
	OwnedByMe      bool   `json:"owned_by_me"`
	DisplayName    string `json:"display_name"`
	BirthDate      string `json:"birth_date,omitempty"`
	BirthPrecision string `json:"birth_precision,omitempty"`
	DeathDate      string `json:"death_date,omitempty"`
	DeathPrecision string `json:"death_precision,omitempty"`
}

type graphUnion struct {
	ID       string `json:"id"`
	Partner1 string `json:"partner1"`
	Partner2 string `json:"partner2,omitempty"`
}

type graphUnionChild struct {
	ID    string `json:"id"`
	Union string `json:"union"`
	Child string `json:"child"`
}

type graphPortrait struct {
	ID            string `json:"id"`
	CollectionID  string `json:"collection_id"`
	PersonID      string `json:"person_id"`
	ProfileID     string `json:"profile_id,omitempty"`
	Source        string `json:"source"`
	Image         string `json:"image"`
	TakenAt       string `json:"taken_at"`
	DatePrecision string `json:"date_precision"`
	Caption       string `json:"caption,omitempty"`
	UploadedBy    string `json:"uploaded_by"`
	Created       string `json:"created"`
}

func handleGetTreeGraph(e *core.RequestEvent) error {
	treeID := strings.TrimSpace(e.Request.PathValue("treeId"))
	if treeID == "" {
		return e.BadRequestError("treeId is required", nil)
	}

	membership, err := e.App.FindFirstRecordByFilter(
		"tree_memberships",
		"tree = {:tree} && user = {:user}",
		dbx.Params{"tree": treeID, "user": e.Auth.Id},
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.ForbiddenError("not a member of this tree", err)
		}
		return e.InternalServerError("failed to verify tree membership", err)
	}

	tree, err := e.App.FindRecordById("trees", treeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.NotFoundError("tree not found", err)
		}
		return e.InternalServerError("failed to load tree", err)
	}

	peopleRecs, err := e.App.FindAllRecords("people", dbx.HashExp{"tree": treeID})
	if err != nil {
		return e.InternalServerError("failed to load people", err)
	}
	e.App.ExpandRecords(peopleRecs, []string{"profile"}, nil)

	people := make([]graphPerson, 0, len(peopleRecs))
	personIDs := make([]any, 0, len(peopleRecs))
	profileToPerson := make(map[string]string, len(peopleRecs))

	for _, p := range peopleRecs {
		personIDs = append(personIDs, p.Id)
		profileID := p.GetString("profile")

		gp := graphPerson{
			ID:             p.Id,
			ProfileID:      profileID,
			Claimed:        profileID != "",
			DisplayName:    p.GetString("display_name"),
			BirthDate:      p.GetString("birth_date"),
			BirthPrecision: p.GetString("birth_precision"),
			DeathDate:      p.GetString("death_date"),
			DeathPrecision: p.GetString("death_precision"),
		}
		if prof := p.ExpandedOne("profile"); prof != nil {
			profileToPerson[prof.Id] = p.Id
			gp.OwnedByMe = prof.GetString("owner_user") == e.Auth.Id
			gp.DisplayName = prof.GetString("display_name")
			gp.BirthDate = prof.GetString("birth_date")
			gp.BirthPrecision = prof.GetString("birth_precision")
			gp.DeathDate = prof.GetString("death_date")
			gp.DeathPrecision = prof.GetString("death_precision")
		}
		people = append(people, gp)
	}

	unionRecs, err := e.App.FindAllRecords("unions", dbx.HashExp{"tree": treeID})
	if err != nil {
		return e.InternalServerError("failed to load unions", err)
	}
	unions := make([]graphUnion, 0, len(unionRecs))
	for _, u := range unionRecs {
		unions = append(unions, graphUnion{
			ID:       u.Id,
			Partner1: u.GetString("partner1"),
			Partner2: u.GetString("partner2"),
		})
	}

	childRecs, err := e.App.FindAllRecords("union_children", dbx.HashExp{"tree": treeID})
	if err != nil {
		return e.InternalServerError("failed to load union children", err)
	}
	unionChildren := make([]graphUnionChild, 0, len(childRecs))
	for _, c := range childRecs {
		unionChildren = append(unionChildren, graphUnionChild{
			ID:    c.Id,
			Union: c.GetString("union"),
			Child: c.GetString("child"),
		})
	}

	portraits := make([]graphPortrait, 0)

	// 1. Tree-owned placeholder portraits attached directly to people in this tree.
	if len(personIDs) > 0 {
		treePortraits, err := e.App.FindAllRecords("portraits", dbx.In("person", personIDs...))
		if err != nil {
			return e.InternalServerError("failed to load tree portraits", err)
		}
		for _, pt := range treePortraits {
			portraits = append(portraits, toGraphPortrait(pt, pt.GetString("person"), "tree"))
		}
	}

	// 2. Shared personal album portraits for profiles present in this tree.
	shareRecs, err := e.App.FindAllRecords("portrait_shares", dbx.HashExp{"tree": treeID})
	if err != nil {
		return e.InternalServerError("failed to load portrait shares", err)
	}
	e.App.ExpandRecords(shareRecs, []string{"portrait"}, nil)
	for _, sh := range shareRecs {
		pt := sh.ExpandedOne("portrait")
		if pt == nil {
			continue
		}
		personID, ok := profileToPerson[pt.GetString("profile")]
		if !ok {
			continue
		}
		portraits = append(portraits, toGraphPortrait(pt, personID, "album"))
	}

	slices.SortFunc(portraits, func(a, b graphPortrait) int {
		if c := cmp.Compare(a.TakenAt, b.TakenAt); c != 0 {
			return c
		}
		return cmp.Compare(a.Created, b.Created)
	})

	return e.JSON(http.StatusOK, map[string]any{
		"tree": map[string]any{
			"id":          tree.Id,
			"name":        tree.GetString("name"),
			"invite_code": tree.GetString("invite_code"),
			"role":        membership.GetString("role"),
		},
		"people":         people,
		"unions":         unions,
		"union_children": unionChildren,
		"portraits":      portraits,
	})
}

func toGraphPortrait(pt *core.Record, personID, source string) graphPortrait {
	return graphPortrait{
		ID:            pt.Id,
		CollectionID:  pt.Collection().Id,
		PersonID:      personID,
		ProfileID:     pt.GetString("profile"),
		Source:        source,
		Image:         pt.GetString("image"),
		TakenAt:       pt.GetString("taken_at"),
		DatePrecision: pt.GetString("date_precision"),
		Caption:       pt.GetString("caption"),
		UploadedBy:    pt.GetString("uploaded_by"),
		Created:       pt.GetString("created"),
	}
}
