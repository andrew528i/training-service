module aft/backend

go 1.24

replace aft/shared => ../shared

require (
	aft/shared v0.0.0-00010101000000-000000000000
	github.com/brianvoe/gofakeit v3.18.0+incompatible
	github.com/google/uuid v1.6.0
	github.com/rs/zerolog v1.34.0
	github.com/stretchr/testify v1.10.0
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.19 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	golang.org/x/sys v0.32.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
