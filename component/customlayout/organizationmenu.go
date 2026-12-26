package customlayout

import (
	"context"
	"log/slog"
	"strings"

	"github.com/downballot/downballot/permissionset"
	"github.com/downballot/ui/component"
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type OrganizationMenu struct {
	app.Compo

	OrganizationID string

	menuItems []blazar.MenuItem
}

var _ app.Updater = (*OrganizationMenu)(nil)

var allMenuItems = []blazar.MenuItem{
	{
		Icon:  component.IconHome,
		Label: "Home",
		To:    "/organization/:organization_id",
	},
	{
		Icon:  component.IconSearch,
		Label: "Search Persons",
		To:    "/organization/:organization_id/person/search",
	},
	{
		Icon:  component.IconGroup,
		Label: "Groups",
		To:    "/organization/:organization_id/group",
	},
	{
		Icon:  component.IconFilter,
		Label: "Filters",
		To:    "/organization/:organization_id/filter",
	},
	{
		Icon:  component.IconPersonField,
		Label: "Person Fields",
		To:    "/organization/:organization_id/person-field",
	},
	{
		Icon:  component.IconUser,
		Label: "Users",
		To:    "/organization/:organization_id/user",
	},
}

func (c *OrganizationMenu) OnUpdate(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationMenu: OnUpdate")
	slog.InfoContext(ctx.Context, "OrganizationMenu: OnUpdate", "OrganizationID", c.OrganizationID)

	var permissionSet permissionset.PermissionSet
	ctx.GetState("organization/"+c.OrganizationID+"/permission-set", &permissionSet)

	for _, item := range allMenuItems {
		newItem := item
		newItem.To = strings.ReplaceAll(newItem.To, ":organization_id", c.OrganizationID)

		route := router.GetRoute(newItem.To)
		if route != nil {
			permissionRequired := permissionset.Permission(route.Meta[MetaPermission])
			if len(permissionRequired) > 0 {
				if !permissionSet.Match(permissionRequired) {
					continue
				}
			}
		}

		c.menuItems = append(c.menuItems, newItem)
	}
	slog.InfoContext(ctx.Context, "OrganizationMenu: OnUpdate", "menuItems", c.menuItems)
}

func (c *OrganizationMenu) Render() app.UI {
	slog.InfoContext(context.TODO(), "OrganizationMenu: Render", "menuItems", c.menuItems)

	return app.Div().
		Class("organizationlayout-menu").
		Body(
			blazar.Menu().
				Menus(c.menuItems...),
			/*
				blazar.Menu().
					Auto(blazar.Automenu().
						RootPath("/organization/"+c.OrganizationID).
						IncludeRoot(false).
						Depth(1).
						BeginningItems(
							blazar.MenuItem{
								Label: "Home",
								Icon:  component.IconHome,
								To:    "/organization/" + c.OrganizationID,
							},
							blazar.MenuItem{
								Label: "Search Persons",
								Icon:  component.IconSearch,
								To:    "/organization/" + c.OrganizationID + "/person/search",
							},
						).
						Flat(true),
					),
			*/
		)
}
