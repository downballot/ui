package page

import (
	"context"
	"log/slog"
	"net/http"
	"sync"

	"github.com/downballot/downballot/downballotapi"
	"github.com/downballot/ui/api"
	"github.com/downballot/ui/component"
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type OrganizationIDFilterIDEditPage struct {
	app.Compo
	component.EmbeddedPage

	loaded bool

	organizationID string
	filterID       string

	name        string
	description string
	filter      string
}

func (c *OrganizationIDFilterIDEditPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationIDFilterIDEditPage: OnNav")

	router.GetActiveRoute(ctx).ReadVariable("organization_id", &c.organizationID)
	router.GetActiveRoute(ctx).ReadVariable("filter_id", &c.filterID)

	slog.InfoContext(ctx.Context, "OrganizationIDFilterIDEditPage: OnNav", "OrganizationID", c.organizationID)
	slog.InfoContext(ctx.Context, "OrganizationIDFilterIDEditPage: OnNav", "FilterID", c.filterID)

	c.Reload(ctx)
}

func (c *OrganizationIDFilterIDEditPage) Reload(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationIDFilterIDEditPage: Reload", "OrganizationID", c.organizationID)
	slog.InfoContext(ctx.Context, "OrganizationIDFilterIDEditPage: Reload", "FilterID", c.filterID)

	if c.organizationID == "" {
		return
	}

	if c.filterID == "" {
		return
	}

	ctx.Async(func() {
		var wg sync.WaitGroup
		wg.Go(func() {
			var output downballotapi.GetFilterResponse
			err := api.Do(ctx, http.MethodGet, "/api/v1/organization/"+c.organizationID+"/filter/"+c.filterID, nil, &output)
			if err != nil {
				slog.ErrorContext(ctx.Context, "Could not get filter", "err", err)
				return
			}

			ctx.Dispatch(func(ctx app.Context) {
				slog.DebugContext(ctx.Context, "OrganizationIDFilterIDEditPage: Reload: Setting filter", "filter", output.Filter)
				c.name = output.Filter.Name
				c.description = output.Filter.Description
				c.filter = output.Filter.Filter
			})
		})
		wg.Wait()

		ctx.Dispatch(func(ctx app.Context) {
			c.loaded = true

			slog.DebugContext(ctx.Context, "OrganizationIDFilterIDEditPage: Reload: Dispatching update")
			ctx.Update()
		})
	})
}

func (c *OrganizationIDFilterIDEditPage) Render() app.UI {
	slog.InfoContext(context.TODO(), "OrganizationIDFilterIDEditPage: Render", "Name", c.name, "Description", c.description, "Filter", c.filter)

	if !c.loaded {
		return c.EmbeddedPage.Wrap(
			app.Div().Text("Loading..."),
		)
	}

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
					Cancel:   true,
					Name:     "Reset",
					Function: c.Reload,
				},
				blazar.FormAction{
					Name:  "Delete",
					Icon:  component.IconDelete,
					Color: "red",
					Function: func(ctx app.Context) {
						ctx.PreventUpdate()

						result := app.Window().Call("confirm", "Are you sure you want to delete this filter?")
						slog.InfoContext(ctx.Context, "OrganizationIDFilterIDEditPage: Delete button clicked", "result", result.Bool())
						if !result.Bool() {
							slog.InfoContext(ctx.Context, "OrganizationIDFilterIDEditPage: Delete button clicked: User cancelled", "result", result.Bool())
							return
						}

						ctx.Async(func() {
							err := api.Do(ctx, http.MethodDelete, "/api/v1/organization/"+c.organizationID+"/filter/"+c.filterID, nil, nil)
							if err != nil {
								slog.ErrorContext(ctx.Context, "Could not delete filter", "err", err)
								return
							}

							ctx.Navigate("/organization/" + c.organizationID + "/filter")
						})
					},
				},
				blazar.FormAction{
					Submit: true,
					Name:   "Save",
					Icon:   component.IconSave,
					Function: func(ctx app.Context) {
						ctx.PreventUpdate()

						ctx.Async(func() {
							input := downballotapi.PatchFilterRequest{
								Name:        &c.name,
								Description: &c.description,
								Filter:      &c.filter,
							}
							var output downballotapi.PatchFilterResponse
							err := api.Do(ctx, http.MethodPatch, "/api/v1/organization/"+c.organizationID+"/filter/"+c.filterID, input, &output)
							if err != nil {
								slog.ErrorContext(ctx.Context, "Could not patch filter", "err", err)
								return
							}

							c.Reload(ctx)
						})
					},
				},
			),
	)
}
