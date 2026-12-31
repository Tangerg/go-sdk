// Copyright 2025 The Go MCP SDK Authors. All rights reserved.
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package json provides internal JSON utilities.

package json

import (
	"bytes"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/segmentio/encoding/json"
)

// defaultMaxDepth is the maximum nesting depth accepted in a JSON document.
// Realistic MCP payloads nest only a handful of levels, so 1000 is far more
// than any legitimate message requires while keeping worst-case parse cost
// bounded.
const defaultMaxDepth = 1000

var errMaxDepthExceeded = fmt.Errorf("json: exceeded maximum nesting depth of %d", defaultMaxDepth)

type Decoder struct {
	dec *json.Decoder
}

func NewDecoder(r io.Reader) *Decoder {
	return newDecoder(r, false)
}

// newDecoder returns a Decoder that decodes as every function of this
// package does: field names match case-sensitively, and with useNumber,
// numbers decode to json.Number. [parseFlags] must stay in step with it.
func newDecoder(r io.Reader, useNumber bool) *Decoder {
	dec := json.NewDecoder(r)
	dec.DontMatchCaseInsensitiveStructFields()
	if useNumber {
		dec.UseNumber()
	}
	return &Decoder{dec: dec}
}

// parseFlags returns the [json.Parse] flags that decode as a Decoder from
// [newDecoder] does.
func parseFlags(useNumber bool) json.ParseFlags {
	flags := json.DontMatchCaseInsensitiveStructFields
	if useNumber {
		flags |= json.UseNumber
	}
	return flags
}

func (d *Decoder) Decode(v any) error {
	return d.dec.Decode(v)
}

func Unmarshal(data []byte, v any) error {
	return unmarshal(data, v, false)
}

func UnmarshalUseNumber(data []byte, v any) error {
	return unmarshal(data, v, true)
}

// unmarshal decodes the first JSON value in data into v exactly as a
// [Decoder] reading data does, but without the Decoder's read buffer of at
// least 32 KiB. Like the Decoder, it first finds the extent of the value,
// here in place, then decodes just that value. Malformed input still goes
// through a Decoder, so its error is exactly the Decoder's.
func unmarshal(data []byte, v any, useNumber bool) error {
	if _, err := scanStructure(data); err != nil {
		return err
	}
	flags := parseFlags(useNumber)
	var value json.RawMessage
	if _, err := json.Parse(data, &value, flags|json.DontCopyRawMessage); err != nil {
		return newDecoder(bytes.NewReader(data), useNumber).Decode(v)
	}
	_, err := json.Parse(value, v, flags)
	return err
}

// scanStructure enforces the depth limit and counts members of the
// outer object. The JSON decoder is responsible for syntax.
func scanStructure(data []byte) (int, error) {
	var (
		depth, members int
		inString       bool
		escaped        bool
	)
	for _, b := range data {
		if inString {
			switch {
			case escaped:
				escaped = false
			case b == '\\':
				escaped = true
			case b == '"':
				inString = false
			}
			continue
		}

		switch b {
		case '"':
			inString = true
		case '{', '[':
			depth++
			if depth > defaultMaxDepth {
				return 0, errMaxDepthExceeded
			}
		case ':':
			if depth == 1 {
				members++
			}
		case '}', ']':
			if depth > 0 {
				depth--
			}
		}
	}
	return members, nil
}

// Object returns the members of one complete object. Values are views
// into data. An omitted member is nil. JSON null is the literal "null".
func Object(data []byte) (map[string]json.RawMessage, error) {
	fields := make(map[string]json.RawMessage)
	members, err := parseContainer(data, &fields)
	if err != nil {
		return nil, err
	}
	if fields == nil {
		return nil, fmt.Errorf("expected a JSON object")
	}
	// Every outer colon denotes a member, but the map holds only one
	// entry per decoded name, even when two spellings use different escapes.
	if len(fields) != members {
		return nil, fmt.Errorf("duplicate object member")
	}
	return fields, nil
}

// Array returns the elements of one complete array as views into data.
func Array(data []byte) ([]json.RawMessage, error) {
	var items []json.RawMessage
	if _, err := parseContainer(data, &items); err != nil {
		return nil, err
	}
	if items == nil {
		return nil, fmt.Errorf("expected a JSON array")
	}
	return items, nil
}

func parseContainer(data []byte, dst any) (int, error) {
	members, err := scanStructure(data)
	if err != nil {
		return 0, err
	}
	if !utf8.Valid(data) {
		return 0, fmt.Errorf("invalid UTF-8")
	}
	rest, err := json.Parse(data, dst, json.DontCopyRawMessage)
	if err != nil {
		return 0, err
	}
	if len(rest) != 0 {
		return 0, fmt.Errorf("unexpected data after JSON value")
	}
	return members, nil
}
