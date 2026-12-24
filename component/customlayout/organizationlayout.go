package customlayout

import (
	"context"
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type OrganizationLayout struct {
	app.Compo
	router.LayoutComponent

	organizationID   string
	organizationName string

	crumbs []blazar.BreadcrumbItem
}

var _ router.Layout = (*OrganizationLayout)(nil)
var _ app.Navigator = (*OrganizationLayout)(nil)
var _ app.Mounter = (*OrganizationLayout)(nil)

func (c *OrganizationLayout) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationLayout: OnMount")
}

func (c *OrganizationLayout) OnUpdate(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationLayout: OnUpdate")
}

func (c *OrganizationLayout) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationLayout: OnNav", "url", ctx.Page().URL())

	router.GetActiveRoute(ctx).ReadVariable("organization_id", &c.organizationID)
	router.GetActiveRoute(ctx).ReadVariable("organization_name", &c.organizationName)

	c.crumbs = blazar.Autocrumbs(ctx)
}

func (c *OrganizationLayout) Render() app.UI {
	slog.InfoContext(context.TODO(), "OrganizationLayout: Render", "OrganizationID", c.organizationID, "OrganizationName", c.organizationName)

	mainLayout := blazar.MainLayout().
		Class("organization-layout").
		HeadlineText(c.organizationName).
		HeadlineBody(
			blazar.BreadcrumbBar().
				Breadcrumbs(c.crumbs...),
		).
		DrawerBody(
			&OrganizationMenu{
				OrganizationID: c.organizationID,
			},
		).
		Body(c.LayoutView())

	return mainLayout
}
