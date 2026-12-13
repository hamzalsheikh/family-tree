package hooks_test

import (
	"testing"

	"familytree/backend/internal/hooks"
	_ "familytree/backend/migrations"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
	"github.com/pocketbase/pocketbase/tools/filesystem"
)

func newTestApp(t *testing.T) *tests.TestApp {
	t.Helper()

	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatalf("new test app: %v", err)
	}
	t.Cleanup(app.Cleanup)

	hooks.Register(app)
	return app
}

func createUser(t *testing.T, app core.App, email, displayName string) *core.Record {
	t.Helper()

	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatalf("find users collection: %v", err)
	}

	u := core.NewRecord(users)
	u.SetEmail(email)
	u.SetPassword("password123")
	u.Set("display_name", displayName)
	if err := app.Save(u); err != nil {
		t.Fatalf("save user %s: %v", email, err)
	}
	return u
}

func TestUserSignupCreatesProfile(t *testing.T) {
	app := newTestApp(t)

	cases := []struct {
		name        string
		email       string
		displayName string
		wantName    string
	}{
		{
			name:        "uses explicit display_name",
			email:       "maya@example.com",
			displayName: "Maya Patel",
			wantName:    "Maya Patel",
		},
		{
			name:        "falls back to email prefix",
			email:       "alex@example.com",
			displayName: "",
			wantName:    "alex",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := createUser(t, app, tc.email, tc.displayName)

			prof, err := app.FindFirstRecordByFilter("profiles", "owner_user = {:id}", dbx.Params{"id": u.Id})
			if err != nil {
				t.Fatalf("expected profile for user %s: %v", u.Id, err)
			}
			if got := prof.GetString("display_name"); got != tc.wantName {
				t.Fatalf("profile display_name = %q, want %q", got, tc.wantName)
			}
		})
	}
}

func TestPortraitXORValidation(t *testing.T) {
	app := newTestApp(t)

	user := createUser(t, app, "owner@example.com", "Owner")
	prof, err := app.FindFirstRecordByFilter("profiles", "owner_user = {:id}", dbx.Params{"id": user.Id})
	if err != nil {
		t.Fatalf("find profile: %v", err)
	}

	treesCol, _ := app.FindCollectionByNameOrId("trees")
	tree := core.NewRecord(treesCol)
	tree.Set("name", "Test Tree")
	tree.Set("invite_code", "testcode123")
	tree.Set("created_by", user.Id)
	if err := app.Save(tree); err != nil {
		t.Fatalf("save tree: %v", err)
	}

	peopleCol, _ := app.FindCollectionByNameOrId("people")
	person := core.NewRecord(peopleCol)
	person.Set("tree", tree.Id)
	person.Set("display_name", "Grandma")
	if err := app.Save(person); err != nil {
		t.Fatalf("save person: %v", err)
	}

	portraitsCol, err := app.FindCollectionByNameOrId("portraits")
	if err != nil {
		t.Fatalf("find portraits collection: %v", err)
	}

	// Minimal 1x1 PNG so FileField mime-type validation passes.
	pngBytes := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
		0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
		0x42, 0x60, 0x82,
	}

	cases := []struct {
		name      string
		profileID string
		personID  string
		wantErr   bool
	}{
		{name: "neither profile nor person", wantErr: true},
		{name: "both profile and person", profileID: prof.Id, personID: person.Id, wantErr: true},
		{name: "profile only", profileID: prof.Id, wantErr: false},
		{name: "person only", personID: person.Id, wantErr: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, err := filesystem.NewFileFromBytes(pngBytes, "photo.png")
			if err != nil {
				t.Fatalf("new file: %v", err)
			}

			rec := core.NewRecord(portraitsCol)
			rec.Set("profile", tc.profileID)
			rec.Set("person", tc.personID)
			rec.Set("uploaded_by", user.Id)
			rec.Set("image", f)
			rec.Set("taken_at", "1998-01-01")
			rec.Set("date_precision", "year")

			err = app.Save(rec)
			if tc.wantErr && err == nil {
				t.Fatalf("expected validation error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestSameTreeIntegrityHooks(t *testing.T) {
	app := newTestApp(t)
	user := createUser(t, app, "owner@example.com", "Owner")

	treesCol, _ := app.FindCollectionByNameOrId("trees")
	newTree := func(code string) *core.Record {
		tr := core.NewRecord(treesCol)
		tr.Set("name", "Tree "+code)
		tr.Set("invite_code", code)
		tr.Set("created_by", user.Id)
		if err := app.Save(tr); err != nil {
			t.Fatalf("save tree %s: %v", code, err)
		}
		return tr
	}
	treeA := newTree("treeA")
	treeB := newTree("treeB")

	peopleCol, _ := app.FindCollectionByNameOrId("people")
	newPerson := func(treeID, name string) *core.Record {
		p := core.NewRecord(peopleCol)
		p.Set("tree", treeID)
		p.Set("display_name", name)
		if err := app.Save(p); err != nil {
			t.Fatalf("save person %s: %v", name, err)
		}
		return p
	}
	pA1 := newPerson(treeA.Id, "Alice")
	pA2 := newPerson(treeA.Id, "Bob")
	pA3 := newPerson(treeA.Id, "Charlie")
	pB1 := newPerson(treeB.Id, "Outsider")

	unionsCol, _ := app.FindCollectionByNameOrId("unions")
	unionCases := []struct {
		name    string
		treeID  string
		p1      string
		p2      string
		wantErr bool
	}{
		{name: "valid same-tree couple", treeID: treeA.Id, p1: pA1.Id, p2: pA2.Id, wantErr: false},
		{name: "rejects self-union", treeID: treeA.Id, p1: pA1.Id, p2: pA1.Id, wantErr: true},
		{name: "rejects cross-tree partner2", treeID: treeA.Id, p1: pA1.Id, p2: pB1.Id, wantErr: true},
		{name: "rejects cross-tree partner1", treeID: treeA.Id, p1: pB1.Id, p2: "", wantErr: true},
	}

	var validUnion *core.Record
	for _, tc := range unionCases {
		t.Run("union/"+tc.name, func(t *testing.T) {
			u := core.NewRecord(unionsCol)
			u.Set("tree", tc.treeID)
			u.Set("partner1", tc.p1)
			u.Set("partner2", tc.p2)
			err := app.Save(u)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tc.wantErr {
				validUnion = u
			}
		})
	}

	ucCol, _ := app.FindCollectionByNameOrId("union_children")
	childCases := []struct {
		name    string
		treeID  string
		unionID string
		childID string
		wantErr bool
	}{
		{name: "valid same-tree child", treeID: treeA.Id, unionID: validUnion.Id, childID: pA3.Id, wantErr: false},
		{name: "rejects cross-tree child", treeID: treeA.Id, unionID: validUnion.Id, childID: pB1.Id, wantErr: true},
		{name: "rejects cross-tree union", treeID: treeB.Id, unionID: validUnion.Id, childID: pB1.Id, wantErr: true},
	}

	for _, tc := range childCases {
		t.Run("union_children/"+tc.name, func(t *testing.T) {
			uc := core.NewRecord(ucCol)
			uc.Set("tree", tc.treeID)
			uc.Set("union", tc.unionID)
			uc.Set("child", tc.childID)
			err := app.Save(uc)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
