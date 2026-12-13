package migrations

import (
	"fmt"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

const (
	memberOfTreeRule = "tree.tree_memberships_via_tree.user ?= @request.auth.id"
	ownerOrMgrRule   = "owner_user = @request.auth.id || managers ?= @request.auth.id"
)

func init() {
	m.Register(upInitialSchema, downInitialSchema)
}

func upInitialSchema(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return fmt.Errorf("find users collection: %w", err)
	}
	if users.Fields.GetByName("display_name") == nil {
		users.Fields.Add(&core.TextField{
			Name: "display_name",
			Max:  120,
		})
		if err := app.Save(users); err != nil {
			return fmt.Errorf("update users collection: %w", err)
		}
	}

	profiles := core.NewBaseCollection("profiles")
	profiles.ListRule = types.Pointer(ownerOrMgrRule)
	profiles.ViewRule = types.Pointer(ownerOrMgrRule)
	profiles.UpdateRule = types.Pointer(ownerOrMgrRule)
	profiles.Fields.Add(
		&core.TextField{Name: "display_name", Required: true, Max: 120},
		&core.TextField{Name: "birth_date", Max: 10},
		&core.SelectField{Name: "birth_precision", MaxSelect: 1, Values: []string{"day", "month", "year"}},
		&core.TextField{Name: "death_date", Max: 10},
		&core.SelectField{Name: "death_precision", MaxSelect: 1, Values: []string{"day", "month", "year"}},
		&core.RelationField{Name: "owner_user", CollectionId: users.Id, MaxSelect: 1},
		&core.RelationField{Name: "managers", CollectionId: users.Id, MaxSelect: 20},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	profiles.Indexes = append(profiles.Indexes,
		"CREATE UNIQUE INDEX idx_profiles_owner_user ON profiles (owner_user) WHERE owner_user != ''",
	)
	if err := app.Save(profiles); err != nil {
		return fmt.Errorf("create profiles collection: %w", err)
	}

	trees := core.NewBaseCollection("trees")
	trees.Fields.Add(
		&core.TextField{Name: "name", Required: true, Max: 120},
		&core.TextField{Name: "invite_code", Required: true, Max: 64},
		&core.RelationField{Name: "created_by", CollectionId: users.Id, Required: true, MaxSelect: 1},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	trees.Indexes = append(trees.Indexes,
		"CREATE UNIQUE INDEX idx_trees_invite_code ON trees (invite_code)",
	)
	if err := app.Save(trees); err != nil {
		return fmt.Errorf("create trees collection: %w", err)
	}

	memberships := core.NewBaseCollection("tree_memberships")
	memberships.ListRule = types.Pointer(memberOfTreeRule)
	memberships.ViewRule = types.Pointer(memberOfTreeRule)
	memberships.Fields.Add(
		&core.RelationField{Name: "tree", CollectionId: trees.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
		&core.RelationField{Name: "user", CollectionId: users.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
		&core.SelectField{Name: "role", Required: true, MaxSelect: 1, Values: []string{"owner", "member"}},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	memberships.Indexes = append(memberships.Indexes,
		"CREATE UNIQUE INDEX idx_tree_memberships_tree_user ON tree_memberships (tree, user)",
	)
	if err := app.Save(memberships); err != nil {
		return fmt.Errorf("create tree_memberships collection: %w", err)
	}

	// Now that tree_memberships exists, attach back-relation read rules to trees.
	trees.ListRule = types.Pointer("tree_memberships_via_tree.user ?= @request.auth.id")
	trees.ViewRule = types.Pointer("tree_memberships_via_tree.user ?= @request.auth.id")
	if err := app.Save(trees); err != nil {
		return fmt.Errorf("update trees rules: %w", err)
	}

	people := core.NewBaseCollection("people")
	people.ListRule = types.Pointer(memberOfTreeRule)
	people.ViewRule = types.Pointer(memberOfTreeRule)
	people.CreateRule = types.Pointer(memberOfTreeRule + ` && profile = ""`)
	people.UpdateRule = types.Pointer(memberOfTreeRule + ` && profile = ""`)
	people.DeleteRule = types.Pointer(memberOfTreeRule + ` && profile = ""`)
	people.Fields.Add(
		&core.RelationField{Name: "tree", CollectionId: trees.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
		&core.RelationField{Name: "profile", CollectionId: profiles.Id, MaxSelect: 1},
		&core.TextField{Name: "display_name", Max: 120},
		&core.TextField{Name: "birth_date", Max: 10},
		&core.SelectField{Name: "birth_precision", MaxSelect: 1, Values: []string{"day", "month", "year"}},
		&core.TextField{Name: "death_date", Max: 10},
		&core.SelectField{Name: "death_precision", MaxSelect: 1, Values: []string{"day", "month", "year"}},
		&core.RelationField{Name: "created_by", CollectionId: users.Id, MaxSelect: 1},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	people.Indexes = append(people.Indexes,
		"CREATE UNIQUE INDEX idx_people_tree_profile ON people (tree, profile) WHERE profile != ''",
	)
	if err := app.Save(people); err != nil {
		return fmt.Errorf("create people collection: %w", err)
	}

	unions := core.NewBaseCollection("unions")
	unions.ListRule = types.Pointer(memberOfTreeRule)
	unions.ViewRule = types.Pointer(memberOfTreeRule)
	unions.CreateRule = types.Pointer(memberOfTreeRule)
	unions.UpdateRule = types.Pointer(memberOfTreeRule)
	unions.DeleteRule = types.Pointer(memberOfTreeRule)
	unions.Fields.Add(
		&core.RelationField{Name: "tree", CollectionId: trees.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
		&core.RelationField{Name: "partner1", CollectionId: people.Id, Required: true, MaxSelect: 1},
		&core.RelationField{Name: "partner2", CollectionId: people.Id, MaxSelect: 1},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	unions.Indexes = append(unions.Indexes,
		"CREATE INDEX idx_unions_tree ON unions (tree)",
	)
	if err := app.Save(unions); err != nil {
		return fmt.Errorf("create unions collection: %w", err)
	}

	unionChildren := core.NewBaseCollection("union_children")
	unionChildren.ListRule = types.Pointer(memberOfTreeRule)
	unionChildren.ViewRule = types.Pointer(memberOfTreeRule)
	unionChildren.CreateRule = types.Pointer(memberOfTreeRule)
	unionChildren.UpdateRule = types.Pointer(memberOfTreeRule)
	unionChildren.DeleteRule = types.Pointer(memberOfTreeRule)
	unionChildren.Fields.Add(
		&core.RelationField{Name: "tree", CollectionId: trees.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
		&core.RelationField{Name: "union", CollectionId: unions.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
		&core.RelationField{Name: "child", CollectionId: people.Id, Required: true, MaxSelect: 1},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	unionChildren.Indexes = append(unionChildren.Indexes,
		"CREATE UNIQUE INDEX idx_union_children_union_child ON union_children (union, child)",
	)
	if err := app.Save(unionChildren); err != nil {
		return fmt.Errorf("create union_children collection: %w", err)
	}

	portraits := core.NewBaseCollection("portraits")
	portraits.Fields.Add(
		&core.RelationField{Name: "profile", CollectionId: profiles.Id, MaxSelect: 1, CascadeDelete: true},
		&core.RelationField{Name: "person", CollectionId: people.Id, MaxSelect: 1, CascadeDelete: true},
		&core.RelationField{Name: "uploaded_by", CollectionId: users.Id, Required: true, MaxSelect: 1},
		&core.FileField{
			Name:      "image",
			Required:  true,
			MaxSelect: 1,
			MaxSize:   15 * 1024 * 1024,
			Protected: true,
			Thumbs:    []string{"256x256t"},
			MimeTypes: []string{"image/jpeg", "image/png", "image/webp", "image/gif"},
		},
		&core.TextField{Name: "taken_at", Required: true, Max: 10},
		&core.SelectField{Name: "date_precision", Required: true, MaxSelect: 1, Values: []string{"day", "month", "year"}},
		&core.TextField{Name: "caption", Max: 500},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	portraits.Indexes = append(portraits.Indexes,
		"CREATE INDEX idx_portraits_profile_taken_at ON portraits (profile, taken_at)",
		"CREATE INDEX idx_portraits_person_taken_at ON portraits (person, taken_at)",
	)
	if err := app.Save(portraits); err != nil {
		return fmt.Errorf("create portraits collection: %w", err)
	}

	portraitShares := core.NewBaseCollection("portrait_shares")
	portraitShares.ListRule = types.Pointer("portrait.profile.owner_user = @request.auth.id || " + memberOfTreeRule)
	portraitShares.ViewRule = types.Pointer("portrait.profile.owner_user = @request.auth.id || " + memberOfTreeRule)
	portraitShares.CreateRule = types.Pointer(`portrait.profile != "" && (portrait.profile.owner_user = @request.auth.id || portrait.profile.managers ?= @request.auth.id) && ` + memberOfTreeRule)
	portraitShares.DeleteRule = types.Pointer("portrait.profile.owner_user = @request.auth.id || portrait.profile.managers ?= @request.auth.id")
	portraitShares.Fields.Add(
		&core.RelationField{Name: "portrait", CollectionId: portraits.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
		&core.RelationField{Name: "tree", CollectionId: trees.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
		&core.AutodateField{Name: "shared_at", OnCreate: true},
	)
	portraitShares.Indexes = append(portraitShares.Indexes,
		"CREATE UNIQUE INDEX idx_portrait_shares_portrait_tree ON portrait_shares (portrait, tree)",
	)
	if err := app.Save(portraitShares); err != nil {
		return fmt.Errorf("create portrait_shares collection: %w", err)
	}

	// Attach portraits rules now that portrait_shares exists for back-relation checks.
	portraitViewRule := "profile.owner_user = @request.auth.id || profile.managers ?= @request.auth.id || person.tree.tree_memberships_via_tree.user ?= @request.auth.id || portrait_shares_via_portrait.tree.tree_memberships_via_tree.user ?= @request.auth.id"
	portraitCreateRule := `(profile != "" && person = "" && (profile.owner_user = @request.auth.id || profile.managers ?= @request.auth.id)) || (person != "" && profile = "" && person.profile = "" && person.tree.tree_memberships_via_tree.user ?= @request.auth.id)`
	portraitModifyRule := `(profile != "" && (profile.owner_user = @request.auth.id || profile.managers ?= @request.auth.id)) || (person != "" && person.tree.tree_memberships_via_tree.user ?= @request.auth.id)`

	portraits.ListRule = types.Pointer(portraitViewRule)
	portraits.ViewRule = types.Pointer(portraitViewRule)
	portraits.CreateRule = types.Pointer(portraitCreateRule)
	portraits.UpdateRule = types.Pointer(portraitModifyRule)
	portraits.DeleteRule = types.Pointer(portraitModifyRule)
	if err := app.Save(portraits); err != nil {
		return fmt.Errorf("update portraits rules: %w", err)
	}

	return nil
}

func downInitialSchema(app core.App) error {
	names := []string{
		"portrait_shares",
		"portraits",
		"union_children",
		"unions",
		"people",
		"tree_memberships",
		"trees",
		"profiles",
	}
	for _, name := range names {
		col, err := app.FindCollectionByNameOrId(name)
		if err != nil {
			continue
		}
		if err := app.Delete(col); err != nil {
			return fmt.Errorf("delete %s collection: %w", name, err)
		}
	}
	return nil
}
