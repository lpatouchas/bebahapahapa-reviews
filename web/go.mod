// This file exists only to fence off the `web/` subtree from the parent Go
// module. The frontend pulls in npm packages (e.g. `flatted`) that ship .go
// files inside `node_modules/`; without a sibling go.mod, `go test ./...`
// from the repo root descends into them. Treating `web/` as its own (empty)
// module makes the toolchain skip over it cleanly.
module github.com/lpatouchas/bebahapahapa-reviews/web

go 1.23
