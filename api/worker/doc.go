// Package worker holds the worker API contract and the Go code generated from it.
//
// openapi.yaml is the source of truth. Edit it and run "make generate"; never
// edit the generated files.
package worker

//go:generate go tool oapi-codegen --config codegen.yaml openapi.yaml
//go:generate go run ../../internal/genstubs -package worker -in api.gen.go -out unimplemented.gen.go
