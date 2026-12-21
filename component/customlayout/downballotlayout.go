package customlayout

import (
	"context"
	"log/slog"

	"github.com/downballot/ui/component"
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type DownballotLayout struct {
	app.Compo
	router.LayoutComponent
}

var _ router.Layout = (*DownballotLayout)(nil)
var _ app.Mounter = (*DownballotLayout)(nil)

func (c *DownballotLayout) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "DownballotLayout: OnMount")
}

func (c *DownballotLayout) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "DownballotLayout: OnNav", "url", ctx.Page().URL())

	var apiToken string
	ctx.GetState("api-token", &apiToken)
	slog.InfoContext(ctx.Context, "State", "api-token", apiToken)
	if apiToken == "" {
		slog.InfoContext(ctx.Context, "DownballotLayout: OnNav: User is not logged in, navigating to login page")
		ctx.Navigate("/login")
		return
	}
}

func (c *DownballotLayout) Render() app.UI {
	slog.InfoContext(context.TODO(), "DownballotLayout: Render")

	return blazar.MainLayout().
		Class("downballot-layout").
		Fullscreen(true).
		HeadlineBody(
			app.A().
				Href("/").
				Text("Downballot"),
		).
		TrailerBody(
			app.Div().
				Style("font-size", "0.6em").
				Body(
					blazar.Item().
						Icon(component.IconUser).
						Label("Profile").
						To("/profile"),
				),
		).
		Body(c.LayoutView())
}
