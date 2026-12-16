package openapi

import _ "embed"

// Spec is the OpenAPI document served at /swagger/openapi.yaml.
//
//go:embed openapi.yaml
var Spec []byte
