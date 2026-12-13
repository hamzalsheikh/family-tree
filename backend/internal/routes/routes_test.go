package routes_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"familytree/backend/internal/hooks"
	"familytree/backend/internal/routes"
	_ "familytree/backend/migrations"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
	"github.com/pocketbase/pocketbase/tools/filesystem"
)

func setupTestApp(t testing.TB) *tests.TestApp {
	t.Helper()

	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatalf("new test app: %v", err)
	}
	hooks.Register(app)
	routes.Register(app)
	return app
}

func createUserAndToken(t testing.TB, app core.App, email, displayName string) (*core.Record, string) {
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
		t.Fatalf("save user: %v", err)
	}

	token, err := u.NewAuthToken()
	if err != nil {
		t.Fatalf("new auth token: %v", err)
	}
	return u, token
}

func TestHealthEndpoint(t *testing.T) {
	scenario := tests.ApiScenario{
		Name:            "health check returns ok",
		Method:          http.MethodGet,
		URL:             "/api/family/health",
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"status":"ok"`},
		TestAppFactory:  setupTestApp,
	}
	scenario.Test(t)
}

func TestCreateTreeRequiresAuth(t *testing.T) {
	scenario := tests.ApiScenario{
		Name:            "unauthenticated create tree is rejected",
		Method:          http.MethodPost,
		URL:             "/api/family/trees",
		Body:            strings.NewReader(`{"name":"Patel Family"}`),
		ExpectedStatus:  http.StatusUnauthorized,
		ExpectedContent: []string{`"status":401`},
		TestAppFactory:  setupTestApp,
	}
	scenario.Test(t)
}

func TestCreateTreeSuccess(t *testing.T) {
	app := setupTestApp(t)
	owner, token := createUserAndToken(t, app, "owner@example.com", "Maya Patel")

	var respBody struct {
		Tree struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			InviteCode string `json:"invite_code"`
		} `json:"tree"`
		MembershipID string `json:"membership_id"`
		PersonID     string `json:"person_id"`
	}

	s := tests.ApiScenario{
		Name:   "authenticated create tree",
		Method: http.MethodPost,
		URL:    "/api/family/trees",
		Headers: map[string]string{
			"Authorization": token,
		},
		Body:            strings.NewReader(`{"name":"Patel Family"}`),
		ExpectedStatus:  http.StatusCreated,
		ExpectedContent: []string{`"name":"Patel Family"`, `"invite_code":`},
		TestAppFactory:  func(t testing.TB) *tests.TestApp { return app },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if err := json.NewDecoder(res.Body).Decode(&respBody); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if respBody.Tree.ID == "" || respBody.Tree.InviteCode == "" {
				t.Fatalf("expected tree id and invite_code, got %+v", respBody.Tree)
			}

			membership, err := app.FindRecordById("tree_memberships", respBody.MembershipID)
			if err != nil {
				t.Fatalf("find membership: %v", err)
			}
			if membership.GetString("role") != "owner" || membership.GetString("user") != owner.Id {
				t.Fatalf("unexpected membership: role=%q user=%q", membership.GetString("role"), membership.GetString("user"))
			}

			person, err := app.FindRecordById("people", respBody.PersonID)
			if err != nil {
				t.Fatalf("find person: %v", err)
			}
			if person.GetString("profile") == "" || person.GetString("tree") != respBody.Tree.ID {
				t.Fatalf("expected claimed person in tree %s, got profile=%q tree=%q",
					respBody.Tree.ID, person.GetString("profile"), person.GetString("tree"))
			}
		},
	}
	s.Test(t)
}

func TestInvitePreviewAndClaimPlaceholder(t *testing.T) {
	app := setupTestApp(t)
	owner, _ := createUserAndToken(t, app, "owner@example.com", "Maya Patel")
	joiner, joinerToken := createUserAndToken(t, app, "grandma@example.com", "Grandma")

	// Seed tree + owner membership + unclaimed placeholder with birth_date.
	treesCol, _ := app.FindCollectionByNameOrId("trees")
	tree := core.NewRecord(treesCol)
	tree.Set("name", "Patel Family")
	tree.Set("invite_code", "invite12345")
	tree.Set("created_by", owner.Id)
	if err := app.Save(tree); err != nil {
		t.Fatalf("save tree: %v", err)
	}

	peopleCol, _ := app.FindCollectionByNameOrId("people")
	placeholder := core.NewRecord(peopleCol)
	placeholder.Set("tree", tree.Id)
	placeholder.Set("display_name", "Grandma")
	placeholder.Set("birth_date", "1942-05-10")
	placeholder.Set("birth_precision", "day")
	if err := app.Save(placeholder); err != nil {
		t.Fatalf("save placeholder: %v", err)
	}

	// 1. Preview invite
	preview := tests.ApiScenario{
		Name:   "preview invite returns unclaimed placeholder",
		Method: http.MethodGet,
		URL:    "/api/family/invites/invite12345",
		Headers: map[string]string{
			"Authorization": joinerToken,
		},
		ExpectedStatus: http.StatusOK,
		ExpectedContent: []string{
			`"name":"Patel Family"`,
			`"already_member":false`,
			`"display_name":"Grandma"`,
		},
		TestAppFactory: func(t testing.TB) *tests.TestApp { return app },
		DisableTestAppCleanup: true,
	}
	preview.Test(t)

	// 2. Claim placeholder
	claim := tests.ApiScenario{
		Name:   "join by claiming placeholder preserves birth info on profile",
		Method: http.MethodPost,
		URL:    "/api/family/invites/invite12345/join",
		Headers: map[string]string{
			"Authorization": joinerToken,
		},
		Body:            strings.NewReader(`{"claim_person_id":"` + placeholder.Id + `"}`),
		ExpectedStatus:  http.StatusCreated,
		ExpectedContent: []string{`"tree_id":"` + tree.Id + `"`, `"person_id":"` + placeholder.Id + `"`},
		TestAppFactory:  func(t testing.TB) *tests.TestApp { return app },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			updatedPerson, err := app.FindRecordById("people", placeholder.Id)
			if err != nil {
				t.Fatalf("find claimed person: %v", err)
			}
			prof, err := app.FindFirstRecordByFilter("profiles", "owner_user = {:id}", dbx.Params{"id": joiner.Id})
			if err != nil {
				t.Fatalf("find joiner profile: %v", err)
			}
			if updatedPerson.GetString("profile") != prof.Id {
				t.Fatalf("person.profile = %q, want %q", updatedPerson.GetString("profile"), prof.Id)
			}
			if prof.GetString("birth_date") != "1942-05-10" || prof.GetString("birth_precision") != "day" {
				t.Fatalf("expected placeholder birth info copied to profile, got %q (%q)",
					prof.GetString("birth_date"), prof.GetString("birth_precision"))
			}
		},
	}
	claim.Test(t)
}

func TestJoinByLinkingToExistingPerson(t *testing.T) {
	app := setupTestApp(t)
	owner, _ := createUserAndToken(t, app, "owner@example.com", "Maya Patel")
	_, joinerToken := createUserAndToken(t, app, "partner@example.com", "Sam Lee")

	treesCol, _ := app.FindCollectionByNameOrId("trees")
	tree := core.NewRecord(treesCol)
	tree.Set("name", "Patel Family")
	tree.Set("invite_code", "linkcode99")
	tree.Set("created_by", owner.Id)
	if err := app.Save(tree); err != nil {
		t.Fatalf("save tree: %v", err)
	}

	ownerProf, _ := app.FindFirstRecordByFilter("profiles", "owner_user = {:id}", dbx.Params{"id": owner.Id})
	peopleCol, _ := app.FindCollectionByNameOrId("people")
	ownerNode := core.NewRecord(peopleCol)
	ownerNode.Set("tree", tree.Id)
	ownerNode.Set("profile", ownerProf.Id)
	ownerNode.Set("display_name", "Maya Patel")
	if err := app.Save(ownerNode); err != nil {
		t.Fatalf("save owner node: %v", err)
	}

	join := tests.ApiScenario{
		Name:   "join by linking as partner creates union",
		Method: http.MethodPost,
		URL:    "/api/family/invites/linkcode99/join",
		Headers: map[string]string{
			"Authorization": joinerToken,
		},
		Body:            strings.NewReader(`{"link_to_person_id":"` + ownerNode.Id + `","relationship":"partner"}`),
		ExpectedStatus:  http.StatusCreated,
		ExpectedContent: []string{`"tree_id":"` + tree.Id + `"`},
		TestAppFactory:  func(t testing.TB) *tests.TestApp { return app },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			unions, err := app.FindAllRecords("unions", dbx.HashExp{"tree": tree.Id})
			if err != nil {
				t.Fatalf("find unions: %v", err)
			}
			if len(unions) != 1 {
				t.Fatalf("expected 1 union, got %d", len(unions))
			}
			if unions[0].GetString("partner1") != ownerNode.Id || unions[0].GetString("partner2") == "" {
				t.Fatalf("unexpected union partners: partner1=%q partner2=%q",
					unions[0].GetString("partner1"), unions[0].GetString("partner2"))
			}
		},
	}
	join.Test(t)
}

func TestGetTreeGraph(t *testing.T) {
	app := setupTestApp(t)
	owner, ownerToken := createUserAndToken(t, app, "owner@example.com", "Maya Patel")
	_, outsiderToken := createUserAndToken(t, app, "outsider@example.com", "Outsider")

	ownerProf, err := app.FindFirstRecordByFilter("profiles", "owner_user = {:id}", dbx.Params{"id": owner.Id})
	if err != nil {
		t.Fatalf("find owner profile: %v", err)
	}
	ownerProf.Set("display_name", "Maya P. (Profile)")
	ownerProf.Set("birth_date", "1992-03-14")
	ownerProf.Set("birth_precision", "day")
	if err := app.Save(ownerProf); err != nil {
		t.Fatalf("update owner profile: %v", err)
	}

	treesCol, _ := app.FindCollectionByNameOrId("trees")
	tree := core.NewRecord(treesCol)
	tree.Set("name", "Patel Family")
	tree.Set("invite_code", "graphcode1")
	tree.Set("created_by", owner.Id)
	if err := app.Save(tree); err != nil {
		t.Fatalf("save tree: %v", err)
	}

	membershipsCol, _ := app.FindCollectionByNameOrId("tree_memberships")
	mem := core.NewRecord(membershipsCol)
	mem.Set("tree", tree.Id)
	mem.Set("user", owner.Id)
	mem.Set("role", "owner")
	if err := app.Save(mem); err != nil {
		t.Fatalf("save membership: %v", err)
	}

	peopleCol, _ := app.FindCollectionByNameOrId("people")
	ownerNode := core.NewRecord(peopleCol)
	ownerNode.Set("tree", tree.Id)
	ownerNode.Set("profile", ownerProf.Id)
	ownerNode.Set("display_name", "Stale Placeholder Name")
	if err := app.Save(ownerNode); err != nil {
		t.Fatalf("save owner node: %v", err)
	}

	placeholder := core.NewRecord(peopleCol)
	placeholder.Set("tree", tree.Id)
	placeholder.Set("display_name", "Grandma")
	placeholder.Set("birth_date", "1942-01-01")
	placeholder.Set("birth_precision", "year")
	if err := app.Save(placeholder); err != nil {
		t.Fatalf("save placeholder: %v", err)
	}

	unionsCol, _ := app.FindCollectionByNameOrId("unions")
	u := core.NewRecord(unionsCol)
	u.Set("tree", tree.Id)
	u.Set("partner1", placeholder.Id)
	if err := app.Save(u); err != nil {
		t.Fatalf("save union: %v", err)
	}

	ucCol, _ := app.FindCollectionByNameOrId("union_children")
	uc := core.NewRecord(ucCol)
	uc.Set("tree", tree.Id)
	uc.Set("union", u.Id)
	uc.Set("child", ownerNode.Id)
	if err := app.Save(uc); err != nil {
		t.Fatalf("save union_child: %v", err)
	}

	// Seed 3 portraits: 1 tree-owned (1975), 1 shared album (2020), 1 unshared album (2024).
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
	portraitsCol, _ := app.FindCollectionByNameOrId("portraits")

	savePortrait := func(profileID, personID, takenAt, caption string) *core.Record {
		f, err := filesystem.NewFileFromBytes(pngBytes, "p.png")
		if err != nil {
			t.Fatalf("new file: %v", err)
		}
		rec := core.NewRecord(portraitsCol)
		rec.Set("profile", profileID)
		rec.Set("person", personID)
		rec.Set("uploaded_by", owner.Id)
		rec.Set("image", f)
		rec.Set("taken_at", takenAt)
		rec.Set("date_precision", "year")
		rec.Set("caption", caption)
		if err := app.Save(rec); err != nil {
			t.Fatalf("save portrait %s: %v", caption, err)
		}
		return rec
	}

	savePortrait("", placeholder.Id, "1975-01-01", "Grandma 1975")
	sharedAlbum := savePortrait(ownerProf.Id, "", "2020-01-01", "Maya Shared")
	savePortrait(ownerProf.Id, "", "2024-01-01", "Maya Private")

	sharesCol, _ := app.FindCollectionByNameOrId("portrait_shares")
	share := core.NewRecord(sharesCol)
	share.Set("portrait", sharedAlbum.Id)
	share.Set("tree", tree.Id)
	if err := app.Save(share); err != nil {
		t.Fatalf("save portrait_share: %v", err)
	}

	// 1. Non-member is rejected with 403.
	forbidden := tests.ApiScenario{
		Name:   "non-member cannot load tree graph",
		Method: http.MethodGet,
		URL:    "/api/family/trees/" + tree.Id + "/graph",
		Headers: map[string]string{
			"Authorization": outsiderToken,
		},
		ExpectedStatus:        http.StatusForbidden,
		ExpectedContent:       []string{`"status":403`},
		TestAppFactory:        func(t testing.TB) *tests.TestApp { return app },
		DisableTestAppCleanup: true,
	}
	forbidden.Test(t)

	// 2. Member receives resolved graph with merged, chronologically sorted visible portraits only.
	allowed := tests.ApiScenario{
		Name:   "member loads resolved graph and visible portraits",
		Method: http.MethodGet,
		URL:    "/api/family/trees/" + tree.Id + "/graph",
		Headers: map[string]string{
			"Authorization": ownerToken,
		},
		ExpectedStatus: http.StatusOK,
		ExpectedContent: []string{
			`"name":"Patel Family"`,
			`"display_name":"Maya P. (Profile)"`,
			`"display_name":"Grandma"`,
			`"caption":"Grandma 1975"`,
			`"caption":"Maya Shared"`,
		},
		NotExpectedContent: []string{
			`"Maya Private"`,
			`"Stale Placeholder Name"`,
		},
		TestAppFactory: func(t testing.TB) *tests.TestApp { return app },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			var payload struct {
				People        []map[string]any `json:"people"`
				Unions        []map[string]any `json:"unions"`
				UnionChildren []map[string]any `json:"union_children"`
				Portraits     []struct {
					PersonID string `json:"person_id"`
					Source   string `json:"source"`
					TakenAt  string `json:"taken_at"`
					Caption  string `json:"caption"`
				} `json:"portraits"`
			}
			if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
				t.Fatalf("decode graph response: %v", err)
			}
			if len(payload.People) != 2 || len(payload.Unions) != 1 || len(payload.UnionChildren) != 1 {
				t.Fatalf("unexpected graph counts: people=%d unions=%d children=%d",
					len(payload.People), len(payload.Unions), len(payload.UnionChildren))
			}
			if len(payload.Portraits) != 2 {
				t.Fatalf("expected 2 visible portraits, got %d", len(payload.Portraits))
			}
			if payload.Portraits[0].Caption != "Grandma 1975" || payload.Portraits[0].Source != "tree" {
				t.Fatalf("unexpected first portrait: %+v", payload.Portraits[0])
			}
			if payload.Portraits[1].Caption != "Maya Shared" || payload.Portraits[1].Source != "album" || payload.Portraits[1].PersonID != ownerNode.Id {
				t.Fatalf("unexpected second portrait: %+v", payload.Portraits[1])
			}
		},
	}
	allowed.Test(t)
}

func TestDirectPeopleUpdateGuardsProfileAndTree(t *testing.T) {
	app := setupTestApp(t)
	owner, ownerToken := createUserAndToken(t, app, "owner@example.com", "Owner")
	other, _ := createUserAndToken(t, app, "other@example.com", "Other")
	otherProf, _ := app.FindFirstRecordByFilter("profiles", "owner_user = {:id}", dbx.Params{"id": other.Id})

	treesCol, _ := app.FindCollectionByNameOrId("trees")
	treeA := core.NewRecord(treesCol)
	treeA.Set("name", "Tree A")
	treeA.Set("invite_code", "guardA")
	treeA.Set("created_by", owner.Id)
	if err := app.Save(treeA); err != nil {
		t.Fatalf("save treeA: %v", err)
	}
	treeB := core.NewRecord(treesCol)
	treeB.Set("name", "Tree B")
	treeB.Set("invite_code", "guardB")
	treeB.Set("created_by", owner.Id)
	if err := app.Save(treeB); err != nil {
		t.Fatalf("save treeB: %v", err)
	}

	memCol, _ := app.FindCollectionByNameOrId("tree_memberships")
	mem := core.NewRecord(memCol)
	mem.Set("tree", treeA.Id)
	mem.Set("user", owner.Id)
	mem.Set("role", "owner")
	if err := app.Save(mem); err != nil {
		t.Fatalf("save membership: %v", err)
	}

	peopleCol, _ := app.FindCollectionByNameOrId("people")
	placeholder := core.NewRecord(peopleCol)
	placeholder.Set("tree", treeA.Id)
	placeholder.Set("display_name", "Grandma")
	if err := app.Save(placeholder); err != nil {
		t.Fatalf("save placeholder: %v", err)
	}

	forbidProfile := tests.ApiScenario{
		Name:   "cannot claim placeholder directly via people PATCH",
		Method: http.MethodPatch,
		URL:    "/api/collections/people/records/" + placeholder.Id,
		Headers: map[string]string{
			"Authorization": ownerToken,
		},
		Body:                  strings.NewReader(`{"profile":"` + otherProf.Id + `"}`),
		ExpectedStatus:        http.StatusForbidden,
		ExpectedContent:       []string{`"status":403`},
		TestAppFactory:        func(t testing.TB) *tests.TestApp { return app },
		DisableTestAppCleanup: true,
	}
	forbidProfile.Test(t)

	forbidTree := tests.ApiScenario{
		Name:   "cannot move placeholder to another tree via people PATCH",
		Method: http.MethodPatch,
		URL:    "/api/collections/people/records/" + placeholder.Id,
		Headers: map[string]string{
			"Authorization": ownerToken,
		},
		Body:            strings.NewReader(`{"tree":"` + treeB.Id + `"}`),
		ExpectedStatus:  http.StatusForbidden,
		ExpectedContent: []string{`"status":403`},
		TestAppFactory:  func(t testing.TB) *tests.TestApp { return app },
	}
	forbidTree.Test(t)
}
