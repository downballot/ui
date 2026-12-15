package page

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/downballot/downballot/downballotapi"
	"github.com/downballot/ui/api"
	"github.com/downballot/ui/component"
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type OrganizationIDPersonFieldNewPage struct {
	app.Compo
	component.EmbeddedPage

	organizationID string

	name               string
	displayName        string
	fieldType          string
	allowEmpty         bool
	allowedRegex       string
	allowedValues      []string
	computedExpression string

	error string
}

func (c *OrganizationIDPersonFieldNewPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationIDPersonFieldNewPage: OnNav")

	router.GetActiveRoute(ctx).ReadVariable("organization_id", &c.organizationID)

	slog.InfoContext(ctx.Context, "OrganizationIDPersonFieldNewPage: OnNav", "OrganizationID", c.organizationID)
}

func (c *OrganizationIDPersonFieldNewPage) Render() app.UI {
	slog.InfoContext(context.TODO(), "OrganizationIDPersonFieldNewPage: Render")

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
					Submit: true,
					Name:   "Create",
					Function: func(ctx app.Context) {
						ctx.PreventUpdate()

						ctx.Async(func() {
							input := downballotapi.CreatePersonFieldRequest{
								Name:               c.name,
								DisplayName:        c.displayName,
								Type:               downballotapi.PersonFieldDefinitionType(c.fieldType),
								AllowEmpty:         c.allowEmpty,
								AllowedRegex:       c.allowedRegex,
								AllowedValues:      c.allowedValues,
								ComputedExpression: c.computedExpression,
							}
							var output downballotapi.CreatePersonFieldResponse
							err := api.Do(ctx, http.MethodPost, "/api/v1/organization/"+c.organizationID+"/person-field", input, &output)
							if err != nil {
								slog.ErrorContext(ctx.Context, "Could not create person field", "err", err)
								return
							}
							slog.InfoContext(ctx.Context, "OrganizationIDPersonFieldNewPage: Create button clicked: Navigating to person field page", "person_field_id", output.PersonField.ID)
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
