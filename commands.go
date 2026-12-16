package permission

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

// CreateRoleCommand is permission:create-role, which creates a role and,
// optionally, its permissions:
//
//	laravel permission:create-role editor posts.create posts.update
type CreateRoleCommand struct{}

// Name returns permission:create-role.
func (*CreateRoleCommand) Name() string { return "permission:create-role" }

// Description describes the command.
func (*CreateRoleCommand) Description() string {
	return "Create a role, and grant it the permissions you list (creating them if needed)"
}

// Arguments describes the role name and its permissions.
func (*CreateRoleCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "name", Description: "The role's name", Required: true},
		{Name: "permissions", Description: "Permissions to grant the role", Many: true},
	}
}

// Run creates the role.
func (*CreateRoleCommand) Run(ctx context.Context, c *console.Console) error {
	name, permissions := c.Args[0], c.Args[1:]
	if _, err := CreateRole(ctx, name); err != nil {
		return err
	}
	for _, p := range permissions {
		if _, err := CreatePermission(ctx, p); err != nil {
			return err
		}
	}
	if err := GivePermissionToRole(ctx, name, permissions...); err != nil {
		return err
	}

	c.Successf("Role %s is ready.", name)

	return nil
}

// CreatePermissionCommand is permission:create-permission, which creates
// permissions:
//
//	laravel permission:create-permission posts.create posts.update
type CreatePermissionCommand struct{}

// Name returns permission:create-permission.
func (*CreatePermissionCommand) Name() string { return "permission:create-permission" }

// Description describes the command.
func (*CreatePermissionCommand) Description() string { return "Create one or more permissions" }

// Arguments describes the permission names.
func (*CreatePermissionCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "names", Description: "The permissions' names", Required: true, Many: true},
	}
}

// Run creates the permissions.
func (*CreatePermissionCommand) Run(ctx context.Context, c *console.Console) error {
	for _, name := range c.Args {
		if _, err := CreatePermission(ctx, name); err != nil {
			return err
		}
	}

	c.Successf("Created %s.", strings.Join(c.Args, ", "))

	return nil
}

// ShowCommand is permission:show, which lists every role with the
// permissions it grants.
type ShowCommand struct{}

// Name returns permission:show.
func (*ShowCommand) Name() string { return "permission:show" }

// Description describes the command.
func (*ShowCommand) Description() string { return "List the roles and the permissions each grants" }

// Run prints the table.
func (*ShowCommand) Run(ctx context.Context, c *console.Console) error {
	roles, err := AllRoles(ctx)
	if err != nil {
		return err
	}
	if len(roles) == 0 {
		c.Info("There are no roles yet. Create one with permission:create-role.")

		return nil
	}

	rows := make([][]string, 0, len(roles))
	for _, role := range roles {
		permissions, err := RolePermissions(ctx, role.Name)
		if err != nil {
			return err
		}
		rows = append(rows, []string{role.Name, strings.Join(permissions, ", ")})
	}
	c.Table([]string{"Role", "Permissions"}, rows)

	return nil
}
