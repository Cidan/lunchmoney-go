// Package lunchmoney drives code generation for the typed DTOs that wrap
// the Lunch Money OpenAPI surface.
//
// To regenerate: run `go generate ./...` from the module root. The
// generated output lives under internal/lmtypes and is intentionally
// private — public types are re-exported from the root package.
package lunchmoney

//go:generate go tool oapi-codegen -config internal/lmtypes/oapi-config.yaml docs/lunchmoney.json
