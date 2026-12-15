package page

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/downballot/downballot/downballotapi"
	"github.com/downballot/ui/api"
	"github.com/downballot/ui/component"
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type OrganizationIDPersonFieldIDEditPage struct {
	app.Compo
	component.EmbeddedPage

	organizationID string
	personFieldID  string

	loaded bool

	name               string
	displayName        string
	fieldType          string
	allowEmpty         bool
	allowedRegex       string
	allowedValues      []string
	computedExpression string

	error string
}

func (c *OrganizationIDPersonFieldIDEditPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationIDPersonFieldIDEditPage: OnNav")

	router.GetActiveRoute(ctx).ReadVariable("organization_id", &c.organizationID)
	router.GetActiveRoute(ctx).ReadVariable("person_field_id", &c.personFieldID)

	slog.InfoContext(ctx.Context, "OrganizationIDPersonFieldIDEditPage: OnNav", "OrganizationID", c.organizationID)
	slog.InfoContext(ctx.Context, "OrganizationIDPersonFieldIDEditPage: OnNav", "PersonFieldID", c.personFieldID)

	c.Reload(ctx)
}

func (c *OrganizationIDPersonFieldIDEditPage) Reload(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationIDPersonFieldIDEditPage: Reload", "OrganizationID", c.organizationID)
	slog.InfoContext(ctx.Context, "OrganizationIDPersonFieldIDEditPage: Reload", "PersonFieldID", c.personFieldID)

	if c.organizationID == "" {
		return
	}

	if c.personFieldID == "" {
		return
	}

	ctx.Async(func() {
		var wg sync.WaitGroup
		wg.Go(func() {
			var output downballotapi.GetPersonFieldResponse
			err := api.Do(ctx, http.MethodGet, "/api/v1/organization/"+c.organizationID+"/person-field/"+c.personFieldID, nil, &output)
			if err != nil {
				slog.ErrorContext(ctx.Context, "Could not get person field", "err", err)
				return
			}

			ctx.Dispatch(func(ctx app.Context) {
				slog.DebugContext(ctx.Context, "OrganizationIDPersonFieldIDEditPage: Reload: Setting person field", "PersonField", output.PersonField)
				c.name = output.PersonField.Name
				c.displayName = output.PersonField.DisplayName
				c.fieldType = string(output.PersonField.Type)
				c.allowEmpty = output.PersonField.AllowEmpty
				c.allowedRegex = output.PersonField.AllowedRegex
				c.allowedValues = output.PersonField.AllowedValues
				c.computedExpression = output.PersonField.ComputedExpression
			})
		})
		wg.Wait()

		ctx.Dispatch(func(ctx app.Context) {
			c.loaded = true

			slog.DebugContext(ctx.Context, "OrganizationIDPersonFieldIDEditPage: Reload: Dispatching update")
			ctx.Update()
		})
	})
}

func (c *OrganizationIDPersonFieldIDEditPage) Render() app.UI {
	slog.InfoContext(context.TODO(), "OrganizationIDPersonFieldIDEditPage: Render")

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
					Label("Display Name").
					Type("text").
					Bind(&c.displayName),
				blazar.Select().
					Label("Type").
					AllowedValue(
						blazar.SelectOption{Label: "", Value: "", Disabled: true},
						blazar.SelectOption{Label: "Boolean", Value: string(downballotapi.PersonFieldDefinitionTypeBoolean)},
						blazar.SelectOption{Label: "Date", Value: string(downballotapi.PersonFieldDefinitionTypeDate)},
						blazar.SelectOption{Label: "Enum", Value: string(downballotapi.PersonFieldDefinitionTypeEnum)},
						blazar.SelectOption{Label: "Integer", Value: string(downballotapi.PersonFieldDefinitionTypeInteger)},
						blazar.SelectOption{Label: "Set", Value: string(downballotapi.PersonFieldDefinitionTypeSet)},
						blazar.SelectOption{Label: "String", Value: string(downballotapi.PersonFieldDefinitionTypeString)},
					).
					Bind(&c.fieldType),
				blazar.Input[bool]().
					Label("Allow Empty").
					Type("checkbox").
					Bind(&c.allowEmpty),
				blazar.Input[string]().
					Label("Allowed Regex").
					Type("text").
					Bind(&c.allowedRegex),
				blazar.Input[string]().
					Label("Allowed Values").
					Type("text").
					Value(strings.Join(c.allowedValues, ",")).
					OnChange(func(ctx app.Context, e htmlevent.Event) {
						var stringValue string
						c.ValueTo(&stringValue)(ctx, e.Event())
						c.allowedValues = strings.Split(stringValue, ",")
						for i := range c.allowedValues {
							c.allowedValues[i] = strings.TrimSpace(c.allowedValues[i])
						}

						ctx.Update()
					}),
				blazar.Input[string]().
					Label("Computed Expression").
					Type("text").
					Bind(&c.computedExpression),
			).
			Action(
				blazar.FormAction{
					Cancel:   true,
					Name:     "Reset",
					Function: c.Reload,
				},
				blazar.FormAction{
					Submit: true,
					Name:   "Save",
					Function: func(ctx app.Context) {
						ctx.PreventUpdate()

						ctx.Async(func() {
							input := downballotapi.PatchPersonFieldRequest{
								Name:               &c.name,
								DisplayName:        &c.displayName,
								Type:               (*downballotapi.PersonFieldDefinitionType)(&c.fieldType),
								AllowEmpty:         &c.allowEmpty,
								AllowedRegex:       &c.allowedRegex,
								AllowedValues:      c.allowedValues,
								ComputedExpression: &c.computedExpression,
							}
							var output downballotapi.PatchPersonFieldResponse
							err := api.Do(ctx, http.MethodPatch, "/api/v1/organization/"+c.organizationID+"/person-field/"+c.personFieldID, input, &output)
							if err != nil {
								slog.ErrorContext(ctx.Context, "Could not create person field", "err", err)
								return
							}
							slog.InfoContext(ctx.Context, "OrganizationIDPersonFieldIDEditPage: Create button clicked: Navigating to person field page", "person_field_id", output.PersonField.ID)
							ctx.Navigate(fmt.Sprintf("/organization/%s/person-field/%s", c.organizationID, output.PersonField.ID))
						})
					},
				},
			),
		app.If(c.error != "", func() app.UI {
			return app.Div().Body(
				app.Span().Text(c.error),
			)
		}),
	)
}
