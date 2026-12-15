// Copyright 2025 The Go MCP SDK Authors. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package mcp

import (
	"encoding/json"
	"errors"
	"fmt"

	internaljson "github.com/Tangerg/go-sdk/internal/json"
)

// A Content is a [TextContent], [ImageContent], [AudioContent],
// [ResourceLink], [EmbeddedResource], [ToolUseContent], or [ToolResultContent].
//
// Note: [ToolUseContent] and [ToolResultContent] are only valid in sampling
// message contexts (CreateMessageParams/CreateMessageResult).
type Content interface {
	MarshalJSON() ([]byte, error)
	contentType() string
}

// TextContent is a textual content.
type TextContent struct {
	Text        string
	Meta        Meta
	Annotations *Annotations
}

func (c *TextContent) MarshalJSON() ([]byte, error) {
	// Custom wire format to ensure the required "text" field is always included, even when empty.
	wire := struct {
		Type        string       `json:"type"`
		Text        string       `json:"text"`
		Meta        Meta         `json:"_meta,omitempty"`
		Annotations *Annotations `json:"annotations,omitempty"`
	}{
		Type:        c.contentType(),
		Text:        c.Text,
		Meta:        c.Meta,
		Annotations: c.Annotations,
	}
	return json.Marshal(wire)
}

func (c *TextContent) contentType() string {
	if c == nil {
		return ""
	}
	return "text"
}

// ImageContent contains base64-encoded image data.
type ImageContent struct {
	Meta        Meta
	Annotations *Annotations
	Data        []byte // base64-encoded
	MIMEType    string
}

func (c *ImageContent) MarshalJSON() ([]byte, error) {
	// Custom wire format to ensure required fields are always included, even when empty.
	data := c.Data
	if data == nil {
		data = []byte{}
	}
	wire := imageAudioWire{
		Type:        c.contentType(),
		MIMEType:    c.MIMEType,
		Data:        data,
		Meta:        c.Meta,
		Annotations: c.Annotations,
	}
	return json.Marshal(wire)
}

func (c *ImageContent) contentType() string {
	if c == nil {
		return ""
	}
	return "image"
}

// AudioContent contains base64-encoded audio data.
type AudioContent struct {
	Data        []byte
	MIMEType    string
	Meta        Meta
	Annotations *Annotations
}

func (c AudioContent) MarshalJSON() ([]byte, error) {
	// Custom wire format to ensure required fields are always included, even when empty.
	data := c.Data
	if data == nil {
		data = []byte{}
	}
	wire := imageAudioWire{
		Type:        c.contentType(),
		MIMEType:    c.MIMEType,
		Data:        data,
		Meta:        c.Meta,
		Annotations: c.Annotations,
	}
	return json.Marshal(wire)
}

func (c *AudioContent) contentType() string {
	if c == nil {
		return ""
	}
	return "audio"
}

// Custom wire format to ensure required fields are always included, even when empty.
type imageAudioWire struct {
	Type        string       `json:"type"`
	MIMEType    string       `json:"mimeType"`
	Data        []byte       `json:"data"`
	Meta        Meta         `json:"_meta,omitempty"`
	Annotations *Annotations `json:"annotations,omitempty"`
}

// ResourceLink is a link to a resource
type ResourceLink struct {
	MIMEType    string       `json:"mimeType,omitempty"`
	URI         string       `json:"uri"`
	Name        string       `json:"name"`
	Title       string       `json:"title,omitempty"`
	Description string       `json:"description,omitempty"`
	Size        *int64       `json:"size,omitempty"`
	Meta        Meta         `json:"_meta,omitempty"`
	Annotations *Annotations `json:"annotations,omitempty"`
	// Icons for the resource link, if any.
	Icons []Icon `json:"icons,omitempty"`
}

func (c *ResourceLink) MarshalJSON() ([]byte, error) {
	type link ResourceLink
	return json.Marshal(struct {
		Type string `json:"type"`
		link
	}{c.contentType(), link(*c)})
}

func (c *ResourceLink) contentType() string {
	if c == nil {
		return ""
	}
	return "resource_link"
}

// EmbeddedResource contains embedded resources.
type EmbeddedResource struct {
	Resource    *ResourceContents
	Meta        Meta
	Annotations *Annotations
}

func (c *EmbeddedResource) MarshalJSON() ([]byte, error) {
	if c.Resource == nil {
		return nil, errors.New("embedded resource requires resource")
	}
	return json.Marshal(struct {
		Type        string            `json:"type"`
		Resource    *ResourceContents `json:"resource"`
		Meta        Meta              `json:"_meta,omitempty"`
		Annotations *Annotations      `json:"annotations,omitempty"`
	}{c.contentType(), c.Resource, c.Meta, c.Annotations})
}

func (c *EmbeddedResource) contentType() string {
	if c == nil {
		return ""
	}
	return "resource"
}

// ToolUseContent represents a request from the assistant to invoke a tool.
// This content type is only valid in sampling messages.
//
// Deprecated: the sampling feature is deprecated as of protocol version
// 2026-07-28 (SEP-2577). It remains functional during the deprecation window
// (at least twelve months). See
// https://modelcontextprotocol.io/seps/2577-deprecate-roots-sampling-and-logging.
type ToolUseContent struct {
	// ID is a unique identifier for this tool use, used to match with ToolResultContent.
	ID string
	// Name is the name of the tool to invoke.
	Name string
	// Input contains the tool arguments as a JSON object.
	Input map[string]any
	Meta  Meta
}

func (c *ToolUseContent) MarshalJSON() ([]byte, error) {
	input := c.Input
	if input == nil {
		input = map[string]any{}
	}
	wire := struct {
		Type  string         `json:"type"`
		ID    string         `json:"id"`
		Name  string         `json:"name"`
		Input map[string]any `json:"input"`
		Meta  Meta           `json:"_meta,omitempty"`
	}{
		Type:  c.contentType(),
		ID:    c.ID,
		Name:  c.Name,
		Input: input,
		Meta:  c.Meta,
	}
	return json.Marshal(wire)
}

func (c *ToolUseContent) contentType() string {
	if c == nil {
		return ""
	}
	return "tool_use"
}

// ToolResultContent represents the result of a tool invocation.
// This content type is only valid in sampling messages with role "user".
//
// Deprecated: the sampling feature is deprecated as of protocol version
// 2026-07-28 (SEP-2577). It remains functional during the deprecation window
// (at least twelve months). See
// https://modelcontextprotocol.io/seps/2577-deprecate-roots-sampling-and-logging.
type ToolResultContent struct {
	// ToolUseID references the ID from the corresponding ToolUseContent.
	ToolUseID string
	// Content holds the unstructured result of the tool call.
	Content []Content
	// StructuredContent holds an optional structured result. Per SEP-2106, it
	// may be any valid JSON value (object, array, or primitive) conforming to
	// the tool's output schema.
	StructuredContent any
	// IsError indicates whether the tool call ended in an error.
	IsError bool
	Meta    Meta
}

func (c *ToolResultContent) MarshalJSON() ([]byte, error) {
	content := c.Content
	if content == nil {
		content = []Content{}
	}
	if err := validateToolContent(content); err != nil {
		return nil, err
	}
	wire := struct {
		Type              string    `json:"type"`
		ToolUseID         string    `json:"toolUseId"`
		Content           []Content `json:"content"`
		StructuredContent any       `json:"structuredContent,omitempty"`
		IsError           bool      `json:"isError,omitempty"`
		Meta              Meta      `json:"_meta,omitempty"`
	}{
		Type:              c.contentType(),
		ToolUseID:         c.ToolUseID,
		Content:           content,
		StructuredContent: c.StructuredContent,
		IsError:           c.IsError,
		Meta:              c.Meta,
	}
	return json.Marshal(wire)
}

func (c *ToolResultContent) contentType() string {
	if c == nil {
		return ""
	}
	return "tool_result"
}

// ResourceContents contains the contents of a specific resource or
// sub-resource. A nil Blob selects text, including an empty Text. A non-nil
// Blob selects binary content, including zero bytes, and requires empty Text.
// Decoding requires exactly one non-null text or blob member.
type ResourceContents struct {
	URI      string `json:"uri"`
	MIMEType string `json:"mimeType,omitempty"`
	Text     string `json:"text,omitempty"`
	Blob     []byte `json:"blob,omitzero"`
	Meta     Meta   `json:"_meta,omitempty"`
}

func (r ResourceContents) MarshalJSON() ([]byte, error) {
	if r.Text != "" && r.Blob != nil {
		return nil, errors.New("resource contents carries both text and blob")
	}
	type resource ResourceContents
	wire := struct {
		resource
		Text *string `json:"text,omitempty"`
	}{resource: resource(r)}
	if r.Blob == nil {
		wire.Text = &r.Text
	}
	return json.Marshal(wire)
}

func (r *ResourceContents) UnmarshalJSON(data []byte) error {
	var d contentDecoder
	if err := internaljson.Unmarshal(data, &d.fields); err != nil {
		return err
	}
	var next ResourceContents
	d.required("uri", &next.URI)
	d.optional("mimeType", &next.MIMEType)
	d.optional("_meta", &next.Meta)
	text, blob := d.fields["text"], d.fields["blob"]
	if (text == nil) == (blob == nil) {
		return errors.New("resource contents requires exactly one text or blob member")
	}
	if text != nil {
		d.required("text", &next.Text)
	} else {
		d.binary("blob", &next.Blob)
	}
	if d.err != nil {
		return d.err
	}
	*r = next
	return nil
}

// Only decode fields defined by the selected kind. An extension on one kind
// can share a name with a field of another kind and have a different type.
type wireContent map[string]json.RawMessage

type contentDecoder struct {
	fields wireContent
	err    error
}

func (d *contentDecoder) required(name string, dst any) {
	if d.err == nil && d.fields[name] == nil {
		d.err = fmt.Errorf("missing content field %q", name)
		return
	}
	d.optional(name, dst)
}

func (d *contentDecoder) optional(name string, dst any) {
	raw := d.fields[name]
	if d.err != nil || raw == nil {
		return
	}
	if string(raw) == "null" {
		d.err = fmt.Errorf("null content field %q", name)
		return
	}
	if err := internaljson.Unmarshal(raw, dst); err != nil {
		d.err = fmt.Errorf("content field %q: %w", name, err)
	}
}

// A []byte destination also accepts an array of numbers, which is not MCP base64.
func (d *contentDecoder) binary(name string, dst *[]byte) {
	if d.err != nil {
		return
	}
	if raw := d.fields[name]; len(raw) == 0 || raw[0] != '"' {
		d.err = fmt.Errorf("content %s must be a base64 string", name)
		return
	}
	d.required(name, dst)
}

// unmarshalContent unmarshals JSON that is either a single content object or
// an array of content objects. A single object is wrapped in a one-element slice.
func unmarshalContent(raw json.RawMessage, allow map[string]bool) ([]Content, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, fmt.Errorf("nil content")
	}
	if raw[0] == '[' {
		var wires []wireContent
		if err := internaljson.Unmarshal(raw, &wires); err != nil {
			return nil, err
		}
		return contentsFromWire(wires, allow)
	}
	var wire wireContent
	if err := internaljson.Unmarshal(raw, &wire); err != nil {
		return nil, err
	}
	c, err := contentFromWire(wire, allow)
	if err != nil {
		return nil, err
	}
	return []Content{c}, nil
}

func contentsFromWire(wires []wireContent, allow map[string]bool) ([]Content, error) {
	blocks := make([]Content, 0, len(wires))
	for _, wire := range wires {
		block, err := contentFromWire(wire, allow)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, block)
	}
	return blocks, nil
}

func contentFromWire(wire wireContent, allow map[string]bool) (Content, error) {
	if wire == nil {
		return nil, fmt.Errorf("nil content")
	}
	d := contentDecoder{fields: wire}
	var kind string
	d.required("type", &kind)
	if d.err != nil {
		return nil, d.err
	}
	if !allow[kind] {
		return nil, fmt.Errorf("invalid content type %q", kind)
	}
	var meta Meta
	d.optional("_meta", &meta)
	var annotations *Annotations
	if kind != "tool_use" && kind != "tool_result" {
		d.optional("annotations", &annotations)
	}
	var block Content
	switch kind {
	case "text":
		c := &TextContent{Meta: meta, Annotations: annotations}
		d.required("text", &c.Text)
		block = c
	case "image", "audio":
		var mimeType string
		d.required("mimeType", &mimeType)
		var data []byte
		d.binary("data", &data)
		if kind == "image" {
			block = &ImageContent{Meta: meta, Annotations: annotations, MIMEType: mimeType, Data: data}
		} else {
			block = &AudioContent{Meta: meta, Annotations: annotations, MIMEType: mimeType, Data: data}
		}
	case "resource_link":
		c := &ResourceLink{Meta: meta, Annotations: annotations}
		d.required("uri", &c.URI)
		d.required("name", &c.Name)
		d.optional("title", &c.Title)
		d.optional("description", &c.Description)
		d.optional("mimeType", &c.MIMEType)
		d.optional("size", &c.Size)
		d.optional("icons", &c.Icons)
		block = c
	case "resource":
		c := &EmbeddedResource{Meta: meta, Annotations: annotations}
		d.required("resource", &c.Resource)
		block = c
	case "tool_use":
		c := &ToolUseContent{Meta: meta}
		d.required("id", &c.ID)
		d.required("name", &c.Name)
		d.required("input", &c.Input)
		block = c
	case "tool_result":
		c := &ToolResultContent{Meta: meta}
		d.required("toolUseId", &c.ToolUseID)
		d.optional("isError", &c.IsError)
		var nested []wireContent
		d.optional("content", &nested)
		if d.err != nil {
			return nil, d.err
		}
		var err error
		c.StructuredContent, err = decodeStructuredContent(d.fields["structuredContent"])
		if err != nil {
			return nil, err
		}
		if nested != nil {
			c.Content, err = contentsFromWire(nested, toolContentAllow)
			if err != nil {
				return nil, fmt.Errorf("tool_result nested content: %w", err)
			}
		}
		block = c
	default:
		return nil, fmt.Errorf("unrecognized content type %q", kind)
	}
	if d.err != nil {
		return nil, d.err
	}
	return block, nil
}

var toolContentAllow = map[string]bool{
	"text": true, "image": true, "audio": true, "resource_link": true, "resource": true,
}

func validateToolContent(content []Content) error {
	for i, block := range content {
		if block == nil || !toolContentAllow[block.contentType()] {
			return fmt.Errorf("invalid tool content at index %d: %T", i, block)
		}
	}
	return nil
}

func decodeStructuredContent(raw json.RawMessage) (any, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var value any
	if err := internaljson.UnmarshalUseNumber(raw, &value); err != nil {
		return nil, err
	}
	// A present JSON null is distinct from an omitted structured result.
	if value == nil {
		return json.RawMessage("null"), nil
	}
	return value, nil
}
