module github.com/krewire/krewire.github.io/site

go 1.27.3

require (
	github.com/krewire/krewire v0.1.0
	github.com/krewire/test v0.1.0
	pkg.krewire.com/go/web/router v0.1.0
)

replace (
	github.com/krewire/krewire => ../../krewire
	github.com/krewire/test => ../../test
	pkg.krewire.com/go/core/env => ../../go/core/env
	pkg.krewire.com/go/core/errors => ../../go/core/errors
	pkg.krewire.com/go/core/log => ../../go/core/log
	pkg.krewire.com/go/security/http => ../../go/security/http
	pkg.krewire.com/go/tui/core => ../../go/tui/core
	pkg.krewire.com/go/tui/term => ../../go/tui/term
	pkg.krewire.com/go/ui/node => ../../go/ui/node
	pkg.krewire.com/go/web/router => ../../go/web/router
	pkg.krewire.com/go/web/server => ../../go/web/server
)
