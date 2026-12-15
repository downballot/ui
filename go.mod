module github.com/downballot/ui

go 1.26.2

require (
	github.com/downballot/downballot v0.1.10
	github.com/go-app-blazar/blazar v0.6.2
	github.com/go-app-blazar/router v0.2.1
	github.com/go-app-blazar/tabler-font v0.1.2
	github.com/google/uuid v1.6.0
	github.com/joho/godotenv v1.5.1
	github.com/lmittmann/tint v1.2.1
	github.com/mattn/go-isatty v0.0.24
	github.com/maxence-charriere/go-app/v11 v11.1.5
	github.com/stretchr/testify v1.12.1
	github.com/tekkamanendless/httperror v1.0.1
	github.com/tekkamanendless/restapiclient v0.2.7
)

require (
	github.com/cenkalti/backoff/v5 v5.0.3 // indirect
	github.com/emicklei/go-restful/v3 v3.13.0 // indirect
	github.com/go-app-blazar/appvalue v0.1.4 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/tekkamanendless/httprequest v0.1.1 // indirect
	github.com/tekkamanendless/restfulwrapper v0.2.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sys v0.45.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	gorm.io/gorm v1.31.1 // indirect
)

//replace github.com/downballot/downballot => ../downballot

// Branch: expand-static-site
//replace github.com/maxence-charriere/go-app/v11 => github.com/tekkamanendless/fork-of-maxence-charriere-go-app/v11 v11.0.0-20260624062618-c2f3e531f36d
// Branch: ddm-master (expand-static-site, support-tel-scheme)
replace github.com/maxence-charriere/go-app/v11 => github.com/tekkamanendless/fork-of-maxence-charriere-go-app/v11 v11.0.0-20260808032732-1170f3332705

//replace github.com/go-app-blazar/blazar => ../../go-app-blazar/blazar
//replace github.com/go-app-blazar/router => ../../go-app-blazar/router
