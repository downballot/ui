package page

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/downballot/downballot/downballotapi"
	"github.com/downballot/ui/api"
	"github.com/downballot/ui/component"
	"github.com/downballot/ui/street"
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/deref"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/router"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type OrganizationIDGroupIDPersonMailingLabelsPage struct {
	app.Compo

	loaded bool

	organizationID string
	groupID        string
	group          *downballotapi.Group

	filter         string
	limit          uint
	splitEvenOdd   bool
	possibleFields []string
	error          string
	persons        []*downballotapi.Person
	filters        []*downballotapi.Filter

	filterOpen bool
	formatOpen bool

	format string

	addresses []string
}

var _ app.Navigator = (*OrganizationIDGroupIDPersonMailingLabelsPage)(nil)

func (c *OrganizationIDGroupIDPersonMailingLabelsPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "OrganizationIDGroupIDPersonMailingLabelsPage: OnNav")

	router.GetActiveRoute(ctx).ReadVariable("organization_id", &c.organizationID)
	router.GetActiveRoute(ctx).ReadVariable("group_id", &c.groupID)

	slog.InfoContext(ctx.Context, "OrganizationIDGroupIDPersonMailingLabelsPage: OnNav", "OrganizationID", c.organizationID)
	slog.InfoContext(ctx.Context, "OrganizationIDGroupIDPersonMailingLabelsPage: OnNav", "GroupID", c.groupID)

	if c.organizationID == "" {
		return
	}

	if c.groupID == "" {
		return
	}

	if c.format == "" {
		c.format = "5164"
	}

	var persistFilter string
	ctx.GetState("persist-organization-id-group-id-person-page-filter", &persistFilter)
	if persistFilter != "" {
		c.filter = persistFilter
	}

	c.limit = 1000
	c.splitEvenOdd = true

	var persistLimit uint
	ctx.GetState("persist-organization-id-group-id-person-page-limit", &persistLimit)
	if persistLimit != 0 {
		c.limit = persistLimit
	}

	var persistSplitEvenOdd *bool
	ctx.GetState("persist-organization-id-group-id-person-page-split-even-odd", &persistSplitEvenOdd)
	if persistSplitEvenOdd == nil {
		slog.InfoContext(ctx.Context, "OrganizationIDGroupIDPersonMailingLabelsPage: OnNav: Persist split even odd is nil.")
	} else {
		slog.InfoContext(ctx.Context, "OrganizationIDGroupIDPersonMailingLabelsPage: OnNav: Persist split even odd is not nil.", "persistSplitEvenOdd", deref.String(persistSplitEvenOdd))
		c.splitEvenOdd = *persistSplitEvenOdd
	}

	if value := ctx.Page().URL().Query().Get("filter"); value != "" {
		c.filter = value
	}
	if value := ctx.Page().URL().Query().Get("limit"); value != "" {
		uintValue, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			slog.ErrorContext(ctx.Context, "Could not parse limit", "err", err)
		} else {
			c.limit = uint(uintValue)
		}
	}

	c.limit = 1000
	c.filterOpen = false

	ctx.Async(func() {
		var wg sync.WaitGroup
		wg.Go(func() {
			var output downballotapi.GetGroupResponse
			err := api.Do(ctx, http.MethodGet, "/api/v1/organization/"+c.organizationID+"/group/"+c.groupID, nil, &output)
			if err != nil {
				slog.ErrorContext(ctx.Context, "Could not get group", "err", err)
				return
			}

			ctx.Dispatch(func(ctx app.Context) {
				slog.InfoContext(ctx.Context, "Dispatch: Setting group", "group", output.Group)
				c.group = output.Group
			})
		})
		wg.Go(func() {
			var output downballotapi.ListFiltersResponse
			err := api.Do(ctx, http.MethodGet, "/api/v1/organization/"+c.organizationID+"/filter", nil, &output)
			if err != nil {
				slog.ErrorContext(ctx.Context, "Could not get filters", "err", err)
				return
			}

			ctx.Dispatch(func(ctx app.Context) {
				slog.InfoContext(ctx.Context, "Dispatch: Setting filters", "len(filters)", len(output.Filters))
				c.filters = output.Filters
			})
		})
		wg.Go(func() {
			var output downballotapi.ListPersonFieldsResponse
			err := api.Do(ctx, http.MethodGet, "/api/v1/organization/"+c.organizationID+"/person-field", nil, &output)
			if err != nil {
				slog.ErrorContext(ctx.Context, "Could not get person fields", "err", err)
				return
			}

			var possibleFields []string
			for _, personField := range output.PersonFields {
				possibleFields = append(possibleFields, personField.Name)
			}
			slices.Sort(possibleFields)

			c.possibleFields = possibleFields
			slog.InfoContext(ctx.Context, "OrganizationIDGroupIDPersonMailingLabelsPage: OnNav: Async", "len(PossibleFields)", len(c.possibleFields))
		})
		wg.Wait()

		ctx.Dispatch(func(ctx app.Context) {
			c.loaded = true

			slog.InfoContext(ctx.Context, "Dispatch: Loading complete.  Searching for persons.")
			c.search(ctx)
		})
	})
}

func (c *OrganizationIDGroupIDPersonMailingLabelsPage) Render() app.UI {
	slog.InfoContext(context.TODO(), "OrganizationIDGroupIDPersonMailingLabelsPage: Render")

	var allPossibleFilterStrings []string
	for _, filter := range c.filters {
		allPossibleFilterStrings = append(allPossibleFilterStrings, filter.Filter)
	}
	slices.Sort(allPossibleFilterStrings)

	if !c.loaded {
		return blazar.Page().Body(
			app.Div().Text("Loading..."),
		)
	}

	if c.group == nil {
		return blazar.Page().Body(
			blazar.StatusBar().
				Text("Not found").
				Bad(),
		)
	}

	return app.Div().
		Body(
			blazar.Page().
				Class("no-print").
				Body(
					blazar.Form().
						Class("no-print").
						Spacer(false).
						Body(
							blazar.Collapse().
								Label("Filter").
								Bind(&c.filterOpen).
								SummaryText(func() string {
									var summary string
									if c.filter == "" {
										summary += "Filter: n/a"
									} else {
										var namedFilter string
										for _, filter := range c.filters {
											if filter.Filter == c.filter {
												namedFilter = filter.Name
												break
											}
										}
										if namedFilter == "" {
											summary += c.filter
										} else {
											summary += namedFilter
										}
									}

									summary += " | Limit: "
									if c.limit == 0 {
										summary += "n/a"
									} else {
										summary += fmt.Sprintf("%d", c.limit)
									}

									return summary
								}()).
								Body(
									app.Div().
										Style("display", "flex").
										Style("flex-direction", "column").
										Body(
											blazar.Select().
												Name("saved_filter").
												Label("Saved Filter").
												AllowedValue(func() []blazar.SelectOption {
													var allowedValues []blazar.SelectOption
													allowedValues = append(allowedValues, blazar.SelectOption{Label: "Select a filter or create your own", Value: ""})
													for _, filter := range c.filters {
														allowedValues = append(allowedValues, blazar.SelectOption{Label: filter.Name, Value: filter.Filter})
													}
													return allowedValues
												}()...).
												Bind(&c.filter).
												OnChange(func(ctx app.Context, e htmlevent.Event) {
													c.ValueTo(&c.filter)(ctx, e.Event())
													ctx.SetState("persist-organization-id-group-id-person-page-filter", c.filter).Persist()
													ctx.Update() // Update so that the other input can be updated.
												}),
											blazar.Input[string]().
												Label("Filter").
												Type("text").
												Placeholder("key = 'value' or ...").
												Bind(&c.filter).
												OnChange(func(ctx app.Context, e htmlevent.Event) {
													ctx.SetState("persist-organization-id-group-id-person-page-filter", c.filter).Persist()
													ctx.Update() // Update so that the other input can be updated.
												}),
											blazar.Input[uint]().
												Label("Limit").
												Type("number").
												Placeholder("1000").
												Bind(&c.limit).
												OnChange(func(ctx app.Context, e htmlevent.Event) {
													ctx.SetState("persist-organization-id-group-id-person-page-limit", c.limit).Persist()
												}),
											blazar.Input[bool]().
												Label("Split Even and Odd addresses").
												Bind(&c.splitEvenOdd).
												OnChange(func(ctx app.Context, e htmlevent.Event) {
													ctx.SetState("persist-organization-id-group-id-person-page-split-even-odd", c.splitEvenOdd).Persist()
												}),
										),
								),
							blazar.Collapse().
								Label("Format").
								Bind(&c.formatOpen).
								SummaryText(c.format).
								Body(
									blazar.Select().
										Label("Format").
										AllowedValue(
											blazar.SelectOption{Label: "Select a format", Value: "", Disabled: true},
											blazar.SelectOption{Label: "5164", Value: "5164"},
										).
										Bind(&c.format),
								),
						).
						Action(
							blazar.FormAction{
								Submit:   true,
								Name:     "Search",
								Icon:     component.IconSearch,
								Function: c.search,
							},
						),
					app.If(c.error != "", func() app.UI {
						return blazar.StatusBar().
							Text(c.error).
							Bad()
					}),
				),
			component.MailingLabels().
				Format(c.format).
				ReturnAddress("Downballot IO\nCanvass Shipping").
				Addresses(c.addresses),
		)
}

func (c *OrganizationIDGroupIDPersonMailingLabelsPage) search(ctx app.Context) {
	queryParameters := url.Values{}
	queryParameters.Set("filter", c.filter)
	queryParameters.Set("limit", fmt.Sprintf("%d", c.limit))
	var output downballotapi.ListPersonsResponse
	err := api.Do(ctx, http.MethodGet, "/api/v1/organization/"+c.organizationID+"/group/"+c.groupID+"/person?"+queryParameters.Encode(), nil, &output)
	if err != nil {
		slog.ErrorContext(ctx.Context, "Could not get persons", "err", err)
		c.error = err.Error()
		return
	}
	c.error = ""

	slog.InfoContext(ctx.Context, "Setting persons", "len(persons)", len(output.Persons))
	c.persons = output.Persons

	slices.SortFunc(c.persons, func(left, right *downballotapi.Person) int {
		leftAddress := street.Canon(left.Fields["residential_address"], c.splitEvenOdd)
		rightAddress := street.Canon(right.Fields["residential_address"], c.splitEvenOdd)

		return strings.Compare(leftAddress, rightAddress)
	})

	c.addresses = []string{}
	for _, person := range c.persons {
		finalAddress := person.Fields["name"]

		{
			var addressLines []string

			lines := strings.Split(person.Fields["residential_address"], ",")
			for len(lines) > 0 {
				if len(lines) == 2 {
					addressLine := lines[0] + ", " + lines[1]
					lines = lines[2:]

					addressLines = append(addressLines, addressLine)
				} else {
					addressLine := lines[0]
					lines = lines[1:]

					addressLines = append(addressLines, addressLine)
				}
			}

			for _, addressLine := range addressLines {
				finalAddress += "\n" + addressLine
			}
		}

		c.addresses = append(c.addresses, finalAddress)
	}

	ctx.Update()
}
