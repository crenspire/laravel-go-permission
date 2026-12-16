package permission_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"github.com/crenspire/laravel-go-permission"
)

// User is the test application's user model.
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AuthIdentifier implements auth.Authenticatable, which ActingAs requires.
func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }

// AuthPassword implements auth.Authenticatable. Test users have no password.
func (u User) AuthPassword() string { return "" }

// AuthRememberToken implements auth.Authenticatable.
func (u User) AuthRememberToken() string { return "" }

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Timestamps()
	})
}

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{permission.New()},
		Migrations: []db.Migration{
			{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				ok := func(r *web.Request) *web.Response { return web.Text("ok") }

				route.Get("/admin", ok).
					Middleware(permission.RequireRole[User]{Roles: []string{"admin"}})
				route.Get("/reports", ok).
					Middleware(permission.RequirePermission[User]{Permissions: []string{"reports.view"}})
			},
		},
	}, with...)
}

func createUser(t testing.TB, ctx context.Context, name string) User {
	t.Helper()

	user := User{Name: name}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}

	return user
}

func must(t testing.TB, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func check(t testing.TB, got bool, err error, want bool) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
