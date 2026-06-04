package accesslist

import (
	"context"
	"fmt"

	"github.com/gravitational/teleport"
	"github.com/gravitational/teleport/lib/auth/authclient"
	"github.com/gravitational/teleport/lib/utils"
	"github.com/gravitational/trace"
)

// Remove deletes an access list. If the list was created with a preset
// (which automatically creates supporting roles), after deletion those
// roles will be listed for the user to optionally manually
// delete with `tctl rm roles/<name>`.
//
// Roles are not automatically deleted for the user since nothing stops a user
// from assigning these roles to other users or referencing them in other roles.
// Deleting a role assigned to other resources will lock a user out of their account.
func (c *Command) Remove(ctx context.Context, client *authclient.Client) error {
	al, err := client.AccessListClient().GetAccessList(ctx, c.accessListName)
	if err != nil {
		return trace.Wrap(err)
	}

	if err := client.AccessListClient().DeleteAccessList(ctx, c.accessListName); err != nil {
		return trace.Wrap(err)
	}

	resp := RemoveJSONResponse{
		RolesToBeDeleted: al.PresetRoleNames(),
	}

	if c.format == teleport.JSON {
		return trace.Wrap(utils.WriteJSON(c.Stdout, resp), "failed to marshal access list delete response")
	}

	fmt.Fprintf(c.Stdout, "Deleted access list %q\n", c.accessListName)
	if len(resp.RolesToBeDeleted) == 0 {
		return nil
	}
	fmt.Fprintln(c.Stdout)
	fmt.Fprintln(c.Stdout, "The following roles are no longer used by this access list:")
	for _, name := range resp.RolesToBeDeleted {
		fmt.Fprintf(c.Stdout, "  - %s\n", name)
	}
	fmt.Fprintln(c.Stdout)
	fmt.Fprintln(c.Stdout, "These roles may still be assigned to users or referenced by other roles.")
	fmt.Fprintln(c.Stdout, "Verify each role is unused before deleting it with:")
	fmt.Fprintln(c.Stdout, "  tctl rm roles/<name>")
	return nil
}

// RemoveJSONResponse is a structured response when `format=json`
// is requested.
type RemoveJSONResponse struct {
	// RolesToBeDeleted contains role names that are no longer
	// valid for the deleted access list.
	RolesToBeDeleted []string `json:"roles_to_be_deleted,omitempty"`
}
