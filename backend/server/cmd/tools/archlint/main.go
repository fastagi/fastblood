// Command archlint runs FastBlood's architecture analyzers:
//
//	go run ./cmd/tools/archlint ./internal/modules/...
//
// orgscope: queries on organization-owned models must be confined to one organization.
// ownedgo:  every goroutine names what stops it.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"app.local/server/cmd/tools/archlint/orgscope"
	"app.local/server/cmd/tools/archlint/ownedgo"
)

func main() {
	multichecker.Main(orgscope.Analyzer, ownedgo.Analyzer)
}
