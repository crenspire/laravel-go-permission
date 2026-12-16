package permission_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/crenspire/laravel-go-permission"
)

func TestRolesGrantTheirPermissions(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	user := createUser(t, ctx, "Ada")

	_, err := permission.CreateRole(ctx, "editor")
	must(t, err)
	for _, name := range []string{"posts.create", "posts.update", "posts.delete"} {
		_, err := permission.CreatePermission(ctx, name)
		must(t, err)
	}
	must(t, permission.GivePermissionToRole(ctx, "editor", "posts.create", "posts.update"))
	must(t, permission.AssignRole(ctx, &user, "editor"))

	allowed, err := permission.HasPermissionTo(ctx, &user, "posts.update")
	check(t, allowed, err, true)
	allowed, err = permission.HasPermissionTo(ctx, &user, "posts.delete")
	check(t, allowed, err, false)
	allowed, err = permission.HasRole(ctx, &user, "editor")
	check(t, allowed, err, true)

	roles, err := permission.RolesOf(ctx, &user)
	must(t, err)
	if !slices.Equal(roles, []string{"editor"}) {
		t.Fatalf("got roles %v", roles)
	}
}

func TestDirectPermissionsAndRevoking(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	user := createUser(t, ctx, "Ada")

	_, err := permission.CreatePermission(ctx, "reports.view")
	must(t, err)
	must(t, permission.GivePermissionTo(ctx, &user, "reports.view"))

	allowed, err := permission.HasPermissionTo(ctx, &user, "reports.view")
	check(t, allowed, err, true)

	must(t, permission.RevokePermissionTo(ctx, &user, "reports.view"))
	allowed, err = permission.HasPermissionTo(ctx, &user, "reports.view")
	check(t, allowed, err, false)
}

func TestSyncingRolesReplacesThem(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	user := createUser(t, ctx, "Ada")
	for _, name := range []string{"admin", "editor", "viewer"} {
		_, err := permission.CreateRole(ctx, name)
		must(t, err)
	}

	must(t, permission.AssignRole(ctx, &user, "admin", "editor"))
	must(t, permission.SyncRoles(ctx, &user, "viewer"))

	roles, err := permission.RolesOf(ctx, &user)
	must(t, err)
	if !slices.Equal(roles, []string{"viewer"}) {
		t.Fatalf("got roles %v, want [viewer]", roles)
	}

	must(t, permission.RemoveRole(ctx, &user, "viewer"))
	allowed, err := permission.HasAnyRole(ctx, &user, "admin", "editor", "viewer")
	check(t, allowed, err, false)
}

func TestRolesDontLeakBetweenModels(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	ada := createUser(t, ctx, "Ada")
	grace := createUser(t, ctx, "Grace")
	_, err := permission.CreateRole(ctx, "admin")
	must(t, err)

	must(t, permission.AssignRole(ctx, &ada, "admin"))

	allowed, err := permission.HasRole(ctx, &grace, "admin")
	check(t, allowed, err, false)
}

func TestUnknownNamesAreErrors(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	user := createUser(t, ctx, "Ada")

	err := permission.AssignRole(ctx, &user, "ghost")

	var notFound *permission.NotFoundError
	if !errors.As(err, &notFound) || notFound.Kind != "role" {
		t.Fatalf("got %v, want a NotFoundError for the role", err)
	}
}

func TestWildcardPermissions(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	user := createUser(t, ctx, "Ada")
	_, err := permission.CreatePermission(ctx, "posts.*")
	must(t, err)
	must(t, permission.GivePermissionTo(ctx, &user, "posts.*"))

	allowed, err := permission.HasPermissionTo(ctx, &user, "posts.update")
	check(t, allowed, err, true)
	allowed, err = permission.HasPermissionTo(ctx, &user, "users.update")
	check(t, allowed, err, false)
}

func TestWildcardsCanBeTurnedOff(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{"PERMISSION_WILDCARDS": "false"}))
	ctx := client.Context()
	user := createUser(t, ctx, "Ada")
	_, err := permission.CreatePermission(ctx, "posts.*")
	must(t, err)
	must(t, permission.GivePermissionTo(ctx, &user, "posts.*"))

	allowed, err := permission.HasPermissionTo(ctx, &user, "posts.update")
	check(t, allowed, err, false)
}

func TestTheSuperAdminRolePassesEveryCheck(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{"PERMISSION_SUPER_ADMIN_ROLE": "super-admin"}))
	ctx := client.Context()
	user := createUser(t, ctx, "Ada")
	_, err := permission.CreateRole(ctx, "super-admin")
	must(t, err)
	must(t, permission.AssignRole(ctx, &user, "super-admin"))

	allowed, err := permission.HasAllPermissions(ctx, &user, "anything.at.all", "billing.refund")
	check(t, allowed, err, true)
}

func TestDeletingARoleTakesItAway(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	user := createUser(t, ctx, "Ada")
	_, err := permission.CreateRole(ctx, "editor")
	must(t, err)
	must(t, permission.AssignRole(ctx, &user, "editor"))

	must(t, permission.DeleteRole(ctx, "editor"))

	allowed, err := permission.HasRole(ctx, &user, "editor")
	check(t, allowed, err, false)
	client.AssertDatabaseMissing("roles", map[string]any{"name": "editor"})
}

func TestTheRoleScopeFindsHolders(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	ada := createUser(t, ctx, "Ada")
	createUser(t, ctx, "Grace")
	_, err := permission.CreateRole(ctx, "admin")
	must(t, err)
	must(t, permission.AssignRole(ctx, &ada, "admin"))

	admins, err := model.Query[User]().Scope(permission.WithRole[User]("admin")).Get(ctx)
	must(t, err)
	if len(admins) != 1 || admins[0].Name != "Ada" {
		t.Fatalf("got %v, want only Ada", admins)
	}
}

func TestTheMiddlewareChecksRolesAndPermissions(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	admin := createUser(t, ctx, "Ada")
	other := createUser(t, ctx, "Grace")
	_, err := permission.CreateRole(ctx, "admin")
	must(t, err)
	_, err = permission.CreatePermission(ctx, "reports.view")
	must(t, err)
	must(t, permission.GivePermissionToRole(ctx, "admin", "reports.view"))
	must(t, permission.AssignRole(ctx, &admin, "admin"))

	client.Get("/admin").AssertUnauthorized()
	client.ActingAs(&other).Get("/admin").AssertForbidden()
	client.ActingAs(&admin).Get("/admin").AssertOK()

	client.ActingAs(&other).Get("/reports").AssertForbidden()
	client.ActingAs(&admin).Get("/reports").AssertOK()
}

func TestTheCreateRoleCommand(t *testing.T) {
	client := newApp(t)

	client.Command("permission:create-role editor posts.create posts.update").AssertSuccessful()

	permissions, err := permission.RolePermissions(client.Context(), "editor")
	must(t, err)
	if !slices.Equal(permissions, []string{"posts.create", "posts.update"}) {
		t.Fatalf("got %v", permissions)
	}
}

func TestAnUnknownKeyTypeStopsTheApplication(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Env:      config.NewEnv(map[string]string{"PERMISSION_KEY_TYPE": "bigint"}),
		Packages: []laravel.Package{permission.New()},
	})

	if err == nil || !strings.Contains(err.Error(), "PERMISSION_KEY_TYPE") {
		t.Fatalf("got %v, want an error about PERMISSION_KEY_TYPE", err)
	}
}

func TestMatches(t *testing.T) {
	tests := []struct {
		granted, permission string
		want                bool
	}{
		{"posts.update", "posts.update", true},
		{"posts.update", "posts.delete", false},
		{"posts.*", "posts.update", true},
		{"posts.*", "posts.comments.delete", true},
		{"posts.*", "posts", false},
		{"*.view", "posts.view", true},
		{"*.view", "posts.update", false},
		{"*", "anything.at.all", true},
	}
	for _, test := range tests {
		if got := permission.Matches(test.granted, test.permission); got != test.want {
			t.Errorf("Matches(%q, %q) = %v, want %v", test.granted, test.permission, got, test.want)
		}
	}
}
