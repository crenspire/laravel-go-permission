package permission

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// Can returns an ability that allows users who hold permission, so you can
// check permissions wherever Laravel takes an [auth.Ability]:
//
//	if err := auth.Authorize(r, permission.Can[models.User]("posts.update")); err != nil {
//		return web.Fail(err)
//	}
//
// The ability queries the database with the context Laravel passes it, the
// request (or the job or command) that checks it.
func Can[U any](permission string) auth.Ability[U] {
	return func(ctx context.Context, user *U) error {
		allowed, err := HasPermissionTo(ctx, user, permission)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

// CanAny returns an ability that allows users who hold at least one of
// permissions.
func CanAny[U any](permissions ...string) auth.Ability[U] {
	return func(ctx context.Context, user *U) error {
		allowed, err := HasAnyPermission(ctx, user, permissions...)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

// IsRole returns an ability that allows users who hold at least one of
// roles.
func IsRole[U any](roles ...string) auth.Ability[U] {
	return func(ctx context.Context, user *U) error {
		allowed, err := HasAnyRole(ctx, user, roles...)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

// OrPermission wraps an ability of your own so that users who hold
// permission may always act, as the authorization guide's orAdmin wrapper
// does for administrators:
//
//	func UpdatePost(post *models.Post) auth.Ability[models.User] {
//		return permission.OrPermission("posts.update-any", func(_ context.Context, user *models.User) error {
//			return auth.Allow(user.ID == post.UserID)
//		})
//	}
func OrPermission[U any](permission string, ability auth.Ability[U]) auth.Ability[U] {
	return func(ctx context.Context, user *U) error {
		allowed, err := HasPermissionTo(ctx, user, permission)
		if err != nil {
			return err
		}
		if allowed {
			return nil
		}

		return ability(ctx, user)
	}
}

// RequireRole is middleware that lets through only logged-in users of type
// U who hold at least one of Roles. Guests get a 401 and other users a 403:
//
//	route.Middleware(permission.RequireRole[models.User]{Roles: []string{"admin"}}).Group(func(route *routing.Router) {
//		// ...
//	})
//
// Add it after the application's auth.Session middleware.
type RequireRole[U any] struct {
	Roles []string
}

// Handle runs the middleware.
func (m RequireRole[U]) Handle(r *web.Request, next web.Next) *web.Response {
	return require(r, next, IsRole[U](m.Roles...))
}

// RequirePermission is middleware that lets through only logged-in users of
// type U who hold at least one of Permissions. Guests get a 401 and other
// users a 403:
//
//	route.Get("/reports", reports.Index).
//		Middleware(permission.RequirePermission[models.User]{Permissions: []string{"reports.view"}})
type RequirePermission[U any] struct {
	Permissions []string
}

// Handle runs the middleware.
func (m RequirePermission[U]) Handle(r *web.Request, next web.Next) *web.Response {
	return require(r, next, CanAny[U](m.Permissions...))
}

func require[U any](r *web.Request, next web.Next, ability auth.Ability[U]) *web.Response {
	if auth.ID(r) == "" {
		return web.Fail(auth.ErrUnauthenticated)
	}
	if err := auth.Authorize(r, ability); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
