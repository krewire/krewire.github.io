module github.com/krewire/krewire.github.io/site

go 1.27.3

require (
	github.com/krewire/krewire v0.1.0
	pkg.krewire.com/go/devtools v0.1.0
	pkg.krewire.com/go/web v0.1.0
)

replace (
	github.com/krewire/krewire => ../../krewire
	pkg.krewire.com/go/devtools => ../../go/devtools
	pkg.krewire.com/go/core => ../../go/core
	pkg.krewire.com/go/security => ../../go/security
	pkg.krewire.com/go/tui => ../../go/tui
	pkg.krewire.com/go/ui => ../../go/ui
	pkg.krewire.com/go/web => ../../go/web
)
