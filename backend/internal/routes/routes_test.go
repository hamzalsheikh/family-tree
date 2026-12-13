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
