module example.com/app

go 1.26.0

require (
	github.com/a-h/templ v0.3.1118
	github.com/kakkky/templrx v0.0.0
)

require github.com/kakkky/hotwire-go v0.6.0 // indirect

replace github.com/kakkky/templrx => ../../../../..
