module github.com/krewire/krewire.github.io/site

go 1.27.3

require (
	github.com/krewire/krewire v0.0.0
	github.com/krewire/test v0.0.0
	go.krewire.com/web/router v0.0.0
)

replace (
	github.com/krewire/krewire => ../../krewire
	github.com/krewire/test => ../../test
	go.krewire.com/core/env => ../../go/core/env
	go.krewire.com/core/errors => ../../go/core/errors
	go.krewire.com/core/log => ../../go/core/log
	go.krewire.com/security/http => ../../go/security/http
	go.krewire.com/tui/core => ../../go/tui/core
	go.krewire.com/tui/term => ../../go/tui/term
	go.krewire.com/ui/node => ../../go/ui/node
	go.krewire.com/web/router => ../../go/web/router
	go.krewire.com/web/server => ../../go/web/server
)
