module github.com/krewire/krewire.github.io/site

go 1.27.3

require (
	pkg.krewire.com/go/app v0.1.0
	pkg.krewire.com/go/testing v0.0.0-00010101000000-000000000000
	pkg.krewire.com/go/web v0.1.0
)

require (
	github.com/chai2010/webp v1.4.0 // indirect
	github.com/disintegration/imaging v1.6.2 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/tdewolff/minify/v2 v2.24.19 // indirect
	github.com/tdewolff/parse/v2 v2.8.16 // indirect
	golang.org/x/image v0.0.0-20211028202545-6944b10bf410 // indirect
	golang.org/x/net v0.62.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	pkg.krewire.com/go/async v0.0.0-00010101000000-000000000000 // indirect
	pkg.krewire.com/go/cloud v0.0.0-00010101000000-000000000000 // indirect
	pkg.krewire.com/go/core v0.1.0 // indirect
	pkg.krewire.com/go/data v0.1.0 // indirect
	pkg.krewire.com/go/messaging v0.1.0 // indirect
	pkg.krewire.com/go/observability v0.1.0 // indirect
	pkg.krewire.com/go/runtime v0.0.0-00010101000000-000000000000 // indirect
	pkg.krewire.com/go/security v0.1.0 // indirect
	pkg.krewire.com/go/tui v0.1.0 // indirect
	pkg.krewire.com/go/ui v0.1.0 // indirect
)

replace (
	pkg.krewire.com/go/app => ../../go/app
	pkg.krewire.com/go/core => ../../go/core
	pkg.krewire.com/go/devtools => ../../go/devtools
	pkg.krewire.com/go/security => ../../go/security
	pkg.krewire.com/go/tui => ../../go/tui
	pkg.krewire.com/go/ui => ../../go/ui
	pkg.krewire.com/go/web => ../../go/web
)

replace pkg.krewire.com/go/async => ../../go/async

replace pkg.krewire.com/go/cloud => ../../go/cloud

replace pkg.krewire.com/go/data => ../../go/data

replace pkg.krewire.com/go/messaging => ../../go/messaging

replace pkg.krewire.com/go/observability => ../../go/observability

replace pkg.krewire.com/go/runtime => ../../go/runtime

replace pkg.krewire.com/go/testing => ../../go/testing
