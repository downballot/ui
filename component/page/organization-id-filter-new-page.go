package page

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/downballot/downballot/downballotapi"
	"github.com/downballot/ui/api"
	"github.com/downballot/ui/component"
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type OrganizationIDFilterNewPage struct {
	app.Compo
	component.EmbeddedPage

	organizationID string

	name        string
	description string
	filter      string
}

func (c *OrganizationIDFilterNewPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationIDFilterNewPage: OnNav")

	router.GetActiveRoute(ctx).ReadVariable("organization_id", &c.organizationID)

	slog.InfoContext(ctx.Context, "OrganizationIDFilterNewPage: OnNav", "OrganizationID", c.organizationID)
}

func (c *OrganizationIDFilterNewPage) Render() app.UI {
	slog.InfoContext(context.TODO(), "OrganizationIDFilterNewPage: Render")

	return c.EmbeddedPage.Wrap(
		blazar.Form().
			Body(
				blazar.Input[string]().
					Label("Name").
					Type("text").
					Bind(&c.name),
				blazar.Input[string]().
					Label("Description").
					Type("text").
					Bind(&c.description),
				blazar.Input[string]().
					Label("Filter").
					Type("text").
					Bind(&c.filter),
			).
			Action(
				blazar.FormAction{
					Submit: true,
					Name:   "Create",
					Function: func(ctx app.Context) {
						ctx.PreventUpdate()

						ctx.Async(func() {
							input := downballotapi.CreateFilterRequest{
								Name:        c.name,
								Description: c.description,
								Filter:      c.filter,
							}
							var output downballotapi.CreateFilterResponse
							err := api.Do(ctx, http.MethodPost, "/api/v1/organization/"+c.organizationID+"/filter", input, &output)
							if err != nil {
								slog.ErrorContext(ctx.Context, "Could not create filter", "err", err)
								return
							}
							slog.InfoContext(ctx.Context, "OrganizationIDFilterNewPage: Create button clicked: Navigating to filter page", "filter_id", output.ID)
							ctx.Navigate(fmt.Sprintf("/organization/%s/filter/%s", c.organizationID, output.ID))
						})
					},
				},
			),
	)
}
