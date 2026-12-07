// Copyright 2026 The Go MCP SDK Authors. All rights reserved.
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package mcp

import (
	"encoding/json"
	"fmt"

	internaljson "github.com/Tangerg/go-sdk/internal/json"
	validation "github.com/santhosh-tekuri/jsonschema/v6"
)

// The form vocabulary uses the SDK's schema declarations. Instance validation
// needs the original JSON: decoded float64 bounds cannot distinguish adjacent
// large integers, and a json.Number must be validated as a number.
type elicitationSchema struct{ schema *validation.Schema }

func compileElicitationSchema(raw []byte) (*elicitationSchema, error) {
	const resource = "urn:mcp:elicitation:form"
	var doc any
	if err := internaljson.UnmarshalUseNumber(raw, &doc); err != nil {
		return nil, err
	}
	compiler := validation.NewCompiler()
	compiler.DefaultDraft(validation.Draft2020)
	// The peer supplies a self-contained form; resolving it never opens a file or network connection.
	compiler.UseLoader(nil)
	if err := compiler.AddResource(resource, doc); err != nil {
		return nil, err
	}
	schema, err := compiler.Compile(resource)
	if err != nil {
		return nil, err
	}
	for name, prop := range schema.Properties {
		if prop.Minimum != nil && prop.Maximum != nil && prop.Maximum.Cmp(prop.Minimum) < 0 {
			return nil, fmt.Errorf("elicit schema property %q has maximum %s less than minimum %s", name, prop.Maximum.RatString(), prop.Minimum.RatString())
		}
		if prop.Default != nil {
			if err := prop.Validate(*prop.Default); err != nil {
				return nil, fmt.Errorf("elicit schema property %q has invalid default: %w", name, err)
			}
		}
	}
	return &elicitationSchema{schema: schema}, nil
}

func (s *elicitationSchema) admit(reply *ElicitResult) error {
	if s == nil || reply.Action != "accept" || reply.Content == nil {
		return nil
	}
	// A handler may return native Go values. Validate exactly what its peer will receive.
	raw, err := json.Marshal(reply.Content)
	if err != nil {
		return err
	}
	var content map[string]any
	if err := internaljson.UnmarshalUseNumber(raw, &content); err != nil {
		return err
	}
	if err := s.schema.Validate(content); err != nil {
		return fmt.Errorf("elicitation result content does not match requested schema: %w", err)
	}
	for name, prop := range s.schema.Properties {
		if _, present := content[name]; !present && prop.Default != nil {
			content[name] = *prop.Default
		}
	}
	reply.Content = content
	return nil
}
