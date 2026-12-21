module github.com/krewire/krewire.github.io/site

go 1.27.3

require (
	pkg.krewire.com/go/app v0.1.0
	pkg.krewire.com/go/devtools v0.1.0
	pkg.krewire.com/go/web v0.1.0
)

replace (
	pkg.krewire.com/go/app => ../../go/app
	pkg.krewire.com/go/devtools => ../../go/devtools
	pkg.krewire.com/go/core => ../../go/core
	pkg.krewire.com/go/security => ../../go/security
	pkg.krewire.com/go/tui => ../../go/tui
	pkg.krewire.com/go/ui => ../../go/ui
	pkg.krewire.com/go/web => ../../go/web
)
