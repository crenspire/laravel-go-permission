// Package permission adds roles and permissions to a Laravel Go application.
//
// Roles group permissions, and any model (usually your User) can hold roles,
// permissions given to it directly, or both:
//
//	permission.CreateRole(ctx, "editor")
//	permission.GivePermissionToRole(ctx, "editor", "posts.create", "posts.update")
//	permission.AssignRole(ctx, &user, "editor")
//
//	allowed, err := permission.HasPermissionTo(ctx, &user, "posts.update")
//
// Install it by listing it in laravel.Options.Packages:
//
//	Packages: []laravel.Package{permission.New()},
package permission

import (
	"context"
	"fmt"
	"slices"

	laravel "go.laravel.com"

	"github.com/crenspire/laravel-go-permission/migrations"
)

// Key types for the model_id columns of the model_has_roles and
// model_has_permissions tables. Pick the one that matches the primary key of
// the models that hold roles.
const (
	// KeyInt stores model keys in a big integer column, for int64 IDs.
	KeyInt = "int"
	// KeyUUID stores model keys in a UUID column, for uuid.UUID IDs.
	KeyUUID = "uuid"
	// KeyString stores model keys in a string column, for ULIDs and other
	// string IDs.
	KeyString = "string"
)

// Config is the package's settings.
type Config struct {
	// KeyType is the column type of model_id in the pivot tables: KeyInt,
	// KeyUUID, or KeyString. PERMISSION_KEY_TYPE sets it, and it is KeyInt
	// unless set. Changing it after the migrations have run needs a migration
	// of your own.
	KeyType string
	// Wildcards lets a granted permission such as posts.* or * match more
	// specific permissions such as posts.update. PERMISSION_WILDCARDS sets
	// it, and it is on unless set.
	Wildcards bool
	// SuperAdminRole names a role whose holders pass every permission check,
	// such as super-admin. PERMISSION_SUPER_ADMIN_ROLE sets it, and no role
	// is a super admin unless set.
	SuperAdminRole string
}

// Permissions is the package. Install it with laravel.Options.Packages.
type Permissions struct {
	configure []func(cfg *Config)
	cfg       Config
}

// New returns the package. Each configure function changes the settings that
// the package read from the environment:
//
//	permission.New(func(cfg *permission.Config) {
//		cfg.SuperAdminRole = "super-admin"
//	})
func New(configure ...func(cfg *Config)) *Permissions {
	return &Permissions{configure: configure}
}

// Register installs the package in an application.
func (p *Permissions) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		KeyType:        env.String("PERMISSION_KEY_TYPE", KeyInt),
		Wildcards:      env.Bool("PERMISSION_WILDCARDS", true),
		SuperAdminRole: env.String("PERMISSION_SUPER_ADMIN_ROLE", ""),
	}
	for _, change := range p.configure {
		change(&cfg)
	}

	if !slices.Contains([]string{KeyInt, KeyUUID, KeyString}, cfg.KeyType) {
		return fmt.Errorf(
			"permission: the key type %q isn't one of int, uuid, or string: set PERMISSION_KEY_TYPE to the type of your users' IDs",
			cfg.KeyType,
		)
	}
	p.cfg = cfg

	app.Services(p)
	app.Migrations(migrations.For(cfg.KeyType)...)
	app.Commands(&CreateRoleCommand{}, &CreatePermissionCommand{}, &ShowCommand{})

	return nil
}

// Config returns the settings the package registered with.
func (p *Permissions) Config() Config {
	return p.cfg
}

// From returns the Permissions that ctx's application installed. It panics if
// the application didn't list the package in laravel.Options.Packages.
func From(ctx context.Context) *Permissions {
	return laravel.ServicesOf[*Permissions](ctx)
}
