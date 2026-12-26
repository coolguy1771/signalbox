// Package admin holds the admin API contract and the Go code generated from it.
//
// openapi.yaml is the source of truth. Edit it and run "make generate"; never
// edit the generated files.
package admin

//go:generate go tool oapi-codegen --config codegen.yaml openapi.yaml
//go:generate go run ../../internal/genstubs -package admin -in api.gen.go -out unimplemented.gen.go
