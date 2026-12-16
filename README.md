# Permission

<!-- crenspire:header -->
[![Go Reference](https://pkg.go.dev/badge/github.com/crenspire/laravel-go-permission.svg)](https://pkg.go.dev/github.com/crenspire/laravel-go-permission) ![Laravel Go 0.3](https://img.shields.io/badge/Laravel%20Go-0.3-ff2d20) ![Go 1.27+](https://img.shields.io/badge/go-1.27%2B-00add8) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Also available for Laravel Rust: [crenspire/laravel-rust-permission](https://github.com/crenspire/laravel-rust-permission).

<!-- crenspire:docs -->
**Documentation:** [crenspire.github.io/laravel-go-permission](https://crenspire.github.io/laravel-go-permission/)

Roles and permissions for [Laravel Go](https://laravel.com/go), in the spirit of `spatie/laravel-permission`.

> [!NOTE]
> Laravel Go is in beta (0.x). This package targets `go.laravel.com` v0.3 and may need changes when the framework releases breaking changes.

- [Installation](#installation)
- [Configuration](#configuration)
- [Roles and permissions](#roles-and-permissions)
- [Giving them to users](#giving-them-to-users)
- [Checking](#checking)
- [Policies and abilities](#policies-and-abilities)
- [Middleware](#middleware)
- [Query scopes](#query-scopes)
- [Commands](#commands)
- [Deleting users](#deleting-users)
- [Testing](#testing)
- [Roadmap](#roadmap)

## Installation

```shell
go get github.com/crenspire/laravel-go-permission
```

List the package in `bootstrap/app.go`:

```go
import "github.com/crenspire/laravel-go-permission"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{permission.New()},
		// ...
	}
}
```

Then run your migrations. The package adds five tables: `roles`, `permissions`, `role_has_permissions`, `model_has_roles`, and `model_has_permissions`.

```shell
laravel migrate
```

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `PERMISSION_KEY_TYPE` | `int` | Column type that stores your models' keys: `int`, `uuid`, or `string`. Set it before the first `migrate`. |
| `PERMISSION_WILDCARDS` | `true` | Let `posts.*` or `*` cover more specific permissions. |
| `PERMISSION_SUPER_ADMIN_ROLE` | none | A role whose holders pass every permission check. |

You may also change settings in code:

```go
permission.New(func(cfg *permission.Config) {
	cfg.SuperAdminRole = "super-admin"
})
```

## Roles and permissions

Permissions are plain names. A dotted style such as `posts.update` works well with wildcards.

```go
permission.CreatePermission(ctx, "posts.create")
permission.CreatePermission(ctx, "posts.update")

permission.CreateRole(ctx, "editor")
permission.GivePermissionToRole(ctx, "editor", "posts.create", "posts.update")

permission.RevokePermissionFromRole(ctx, "editor", "posts.update")
permission.SyncRolePermissions(ctx, "editor", "posts.create")

permission.DeleteRole(ctx, "editor")
```

`CreateRole` and `CreatePermission` return the existing row when the name is already taken, so they are safe to call from seeders. Giving a role or permission that doesn't exist returns a `*permission.NotFoundError`, which `web.Fail` turns into a `404`.

## Giving them to users

Any model with an `ID` can hold roles and permissions. The functions are generic, so the model type is checked when your application compiles:

```go
permission.AssignRole(r, &user, "editor")
permission.RemoveRole(r, &user, "editor")
permission.SyncRoles(r, &user, "viewer")

permission.GivePermissionTo(r, &user, "reports.view")
permission.RevokePermissionTo(r, &user, "reports.view")
permission.SyncPermissions(r, &user, "reports.view")
```

Rows are keyed by the model's morph name (see `model.MorphName`) and primary key, so teams, API clients, or any other model can hold roles too.

## Checking

```go
ok, err := permission.HasRole(r, &user, "editor")
ok, err = permission.HasAnyRole(r, &user, "admin", "editor")
ok, err = permission.HasAllRoles(r, &user, "admin", "editor")

ok, err = permission.HasPermissionTo(r, &user, "posts.update")
ok, err = permission.HasAnyPermission(r, &user, "posts.update", "posts.delete")
ok, err = permission.HasAllPermissions(r, &user, "posts.update", "posts.delete")

roles, err := permission.RolesOf(r, &user)
names, err := permission.PermissionsOf(r, &user)
```

Permission checks count both direct permissions and the permissions of the user's roles. With wildcards on, a granted `posts.*` covers `posts.update` and `posts.comments.delete`, `*.view` covers `posts.view`, and `*` covers everything. `permission.Matches(granted, permission)` exposes the same rule.

## Policies and abilities

`permission.Can` returns an `auth.Ability`, so it works anywhere Laravel checks one:

```go
if err := auth.Authorize(r, permission.Can[models.User]("posts.update")); err != nil {
	return web.Fail(err)
}

canDelete, err := auth.Can(r, permission.Can[models.User]("posts.delete"))
```

The ability queries the database with the context Laravel passes it, so `Can`, `CanAny`, `IsRole` and `OrPermission` no longer take a `ctx` argument as they did for Laravel Go v0.1. `CanAny` and `IsRole` work the same way. To let a permission override one of your own policies, wrap it with `OrPermission`, much like the `orAdmin` wrapper in the authorization guide:

```go
func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return permission.OrPermission("posts.update-any", func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == post.UserID)
	})
}
```

## Middleware

Protect routes with `RequireRole` or `RequirePermission`. Each lets a user through when they hold at least one of the names you list. Guests get a `401`, and other users a `403`:

```go
route.Middleware(permission.RequireRole[models.User]{Roles: []string{"admin"}}).Group(func(route *routing.Router) {
	route.Get("/admin", admin.Dashboard)
})

route.Get("/reports", reports.Index).
	Middleware(permission.RequirePermission[models.User]{Permissions: []string{"reports.view"}})
```

The middleware reads the logged-in user, so it must run after `auth.Session`.

## Query scopes

```go
editors, err := model.Query[models.User]().Scope(permission.WithRole[models.User]("editor")).Get(r)
others, err := model.Query[models.User]().Scope(permission.WithoutRole[models.User]("editor")).Get(r)
viewers, err := model.Query[models.User]().Scope(permission.WithPermission[models.User]("reports.view")).Get(r)
```

The scopes match on the model's `id` column and compare permission names exactly. They don't apply wildcards or the super admin role.

## Commands

```shell
laravel permission:create-permission posts.create posts.update
laravel permission:create-role editor posts.create posts.update
laravel permission:show
```

`permission:create-role` creates any permissions you list that don't exist yet.

## Deleting users

The pivot tables can't hold a foreign key to every model type, so remove a model's roles and permissions when you delete it:

```go
err := permission.Forget(r, &user)
```

## Testing

```shell
go test ./...
```

The tests use an in-memory SQLite database, so they need no services.

## Roadmap

- Caching each model's permissions, with invalidation when roles change
- Teams (roles scoped to a team or tenant)
- Guards, for applications with more than one user type
- `Can` helpers for views and Inertia shared props

## More packages

This package is one of crenspire's community packages for Laravel Go. See them all at [github.com/crenspire](https://github.com/crenspire).

## License

MIT
