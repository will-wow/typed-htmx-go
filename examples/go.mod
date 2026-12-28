module github.com/will-wow/typed-htmx-go/examples

go 1.26.0

require (
	github.com/PuerkitoBio/goquery v1.14.0
	github.com/a-h/templ v0.3.1118
	github.com/angelofallars/htmx-go v0.5.0
	github.com/lithammer/dedent v1.1.0
	github.com/will-wow/typed-htmx-go v0.2.1
	maragu.dev/gomponents v1.4.0
)

require (
	github.com/andybalholm/cascadia v1.3.5 // indirect
	golang.org/x/net v0.65.0 // indirect
)

// Build the examples against the library in this repo.
replace github.com/will-wow/typed-htmx-go => ../
