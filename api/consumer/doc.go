// Package consumer holds the consumer API contract and the Go code generated from it.
//
// openapi.yaml is the source of truth. Edit it and run "make generate"; never
// edit the generated files.
package consumer

//go:generate go tool oapi-codegen --config codegen.yaml openapi.yaml
//go:generate go run ../../internal/genstubs -package consumer -in api.gen.go -out unimplemented.gen.go
