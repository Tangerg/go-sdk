// Copyright 2025 The Go MCP SDK Authors. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package mcp_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Tangerg/go-sdk/mcp"
	"github.com/google/go-cmp/cmp"
)

func TestContent(t *testing.T) {
	tests := []struct {
		in   mcp.Content
		want string // json serialization
	}{
		{
			&mcp.TextContent{Text: "hello"},
			`{"type":"text","text":"hello"}`,
		},
		{
			&mcp.TextContent{Text: ""},
			`{"type":"text","text":""}`,
		},
		{
			&mcp.TextContent{},
			`{"type":"text","text":""}`,
		},
		{
			&mcp.TextContent{
				Text:        "hello",
				Meta:        mcp.Meta{"key": json.RawMessage("\"value\"")},
				Annotations: &mcp.Annotations{Priority: "1"},
			},
			`{"type":"text","text":"hello","_meta":{"key":"value"},"annotations":{"priority":1}}`,
		},
		{
			&mcp.ImageContent{
				Data:     []byte("a1b2c3"),
				MIMEType: "image/png",
			},
			`{"type":"image","mimeType":"image/png","data":"YTFiMmMz"}`,
		},
		{
			&mcp.ImageContent{MIMEType: "image/png", Data: []byte{}},
			`{"type":"image","mimeType":"image/png","data":""}`,
		},
		{
			&mcp.ImageContent{Data: []byte("test")},
			`{"type":"image","mimeType":"","data":"dGVzdA=="}`,
		},
		{
			&mcp.ImageContent{
				Data:        []byte("a1b2c3"),
				MIMEType:    "image/png",
				Meta:        mcp.Meta{"key": json.RawMessage("\"value\"")},
				Annotations: &mcp.Annotations{Priority: "1"},
			},
			`{"type":"image","mimeType":"image/png","data":"YTFiMmMz","_meta":{"key":"value"},"annotations":{"priority":1}}`,
		},
		{
			&mcp.AudioContent{
				Data:     []byte("a1b2c3"),
				MIMEType: "audio/wav",
			},
			`{"type":"audio","mimeType":"audio/wav","data":"YTFiMmMz"}`,
		},
		{
			&mcp.AudioContent{MIMEType: "audio/wav", Data: []byte{}},
			`{"type":"audio","mimeType":"audio/wav","data":""}`,
		},
		{
			&mcp.AudioContent{Data: []byte("test")},
			`{"type":"audio","mimeType":"","data":"dGVzdA=="}`,
		},
		{
			&mcp.AudioContent{
				Data:        []byte("a1b2c3"),
				MIMEType:    "audio/wav",
				Meta:        mcp.Meta{"key": json.RawMessage("\"value\"")},
				Annotations: &mcp.Annotations{Priority: "1"},
			},
			`{"type":"audio","mimeType":"audio/wav","data":"YTFiMmMz","_meta":{"key":"value"},"annotations":{"priority":1}}`,
		},
		{
			&mcp.EmbeddedResource{
				Resource: &mcp.ResourceContents{URI: "file://foo", MIMEType: "text", Text: "abc"},
			},
			`{"type":"resource","resource":{"uri":"file://foo","mimeType":"text","text":"abc"}}`,
		},
		{
			&mcp.EmbeddedResource{
				Resource: &mcp.ResourceContents{URI: "file://foo", MIMEType: "image/png", Blob: []byte("a1b2c3")},
			},
			`{"type":"resource","resource":{"uri":"file://foo","mimeType":"image/png","blob":"YTFiMmMz"}}`,
		},
		{
			&mcp.EmbeddedResource{
				Resource:    &mcp.ResourceContents{URI: "file://foo", MIMEType: "text", Text: "abc"},
				Meta:        mcp.Meta{"key": json.RawMessage("\"value\"")},
				Annotations: &mcp.Annotations{Priority: "1"},
			},
			`{"type":"resource","resource":{"uri":"file://foo","mimeType":"text","text":"abc"},"_meta":{"key":"value"},"annotations":{"priority":1}}`,
		},
		{&mcp.ResourceLink{URI: "urn:doc"}, `{"type":"resource_link","uri":"urn:doc","name":""}`},
		{
			&mcp.ResourceLink{URI: "file:///reports/q3.pdf"},
			`{"type":"resource_link","uri":"file:///reports/q3.pdf","name":""}`,
		},
		{
			&mcp.ResourceLink{
				URI:  "file:///path/to/file.txt",
				Name: "file.txt",
			},
			`{"type":"resource_link","uri":"file:///path/to/file.txt","name":"file.txt"}`,
		},
		{
			&mcp.ResourceLink{
				URI:         "https://example.com/resource",
				Name:        "Example Resource",
				Title:       "A comprehensive example resource",
				Description: "This resource demonstrates all fields",
				MIMEType:    "text/plain",
				Meta:        mcp.Meta{"custom": json.RawMessage("\"metadata\"")},
				Icons:       []mcp.Icon{{Source: "foobar", MIMEType: "image/png", Sizes: []string{"48x48"}, Theme: mcp.IconThemeLight}},
			},
			`{"type":"resource_link","mimeType":"text/plain","uri":"https://example.com/resource","name":"Example Resource","title":"A comprehensive example resource","description":"This resource demonstrates all fields","_meta":{"custom":"metadata"},"icons":[{"src":"foobar","mimeType":"image/png","sizes":["48x48"],"theme":"light"}]}`,
		},
	}

	for _, test := range tests {
		got, err := json.Marshal(test.in)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(test.want, string(got)); diff != "" {
			t.Errorf("json.Marshal(%v) mismatch (-want +got):\n%s", test.in, diff)
		}
		result := fmt.Sprintf(`{"content":[%s]}`, string(got))
		var out mcp.CallToolResult
		if err := json.Unmarshal([]byte(result), &out); err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(test.in, out.Content[0]); diff != "" {
			t.Errorf("json.Unmarshal(%q) mismatch (-want +got):\n%s", string(got), diff)
		}
	}
}

func TestContentRequiredFields(t *testing.T) {
	for _, block := range []string{
		`{"type":"text"}`, `{"type":"text","text":null}`,
		`{"type":"image","mimeType":"image/png"}`, `{"type":"image","data":"AQ=="}`,
		`{"type":"audio","mimeType":"audio/wav","data":null}`,
		`{"type":"audio","mimeType":"audio/wav","data":[1]}`,
		`{"type":"resource_link","uri":"urn:doc"}`,
		`{"type":"resource_link","uri":"urn:doc","name":null}`,
		`{"type":"resource_link","name":""}`,
		`{"type":"resource"}`, `{"type":"resource","resource":{"text":"x"}}`,
		`{"type":"resource_link","uri":"urn:icon","name":"doc","icons":[{"src":"urn:i","sizes":["32x32",null]}]}`,
		`{"type":"resource_link","uri":"urn:doc","name":"","icons":[{}]}`,
		`{"type":"resource_link","uri":"urn:doc","name":"","icons":[{"src":"urn:i","theme":"invalid"}]}`,
		`{"type":"text","text":"ok","annotations":{"priority":-1}}`,
		`{"type":"text","text":"ok","annotations":{"priority":1.5}}`,
		`{"type":"text","text":"ok","annotations":{"audience":["other"]}}`,
		`{"type":"text","text":"ok","annotations":{"lastModified":"?"}}`,
		`{"type":"text","text":"ok","annotations":null}`,
		`{"type":"text","text":"ok","annotations":{"priority":null}}`,
		`{"type":"text","text":"ok","annotations":{"lastModified":""}}`,
		`{"type":"resource_link","uri":"urn:doc","name":"","_meta":null}`,
		`{"type":"resource_link","uri":"urn:doc","name":"","title":null}`,
	} {
		var result mcp.CallToolResult
		if err := json.Unmarshal([]byte(`{"content":[`+block+`]}`), &result); err == nil {
			t.Errorf("accepted %s", block)
		}
	}
	if _, err := json.Marshal(&mcp.EmbeddedResource{}); err == nil {
		t.Error("encoded missing resource")
	}
}

func TestInvalidContentAnnotations(t *testing.T) {
	for _, block := range []mcp.Content{
		&mcp.TextContent{Text: "x", Annotations: &mcp.Annotations{Priority: "2"}},
		&mcp.ResourceLink{URI: "urn:doc", Icons: []mcp.Icon{{Source: "urn:i", Theme: "unknown"}}},
	} {
		if _, err := json.Marshal(block); err == nil {
			t.Errorf("encoded invalid %T", block)
		}
	}
}

func TestToolContentKinds(t *testing.T) {
	for _, block := range []mcp.Content{nil, (*mcp.TextContent)(nil), &mcp.ToolResultContent{}, &mcp.ToolUseContent{}} {
		for _, result := range []any{&mcp.CallToolResult{Content: []mcp.Content{block}}, &mcp.ToolResultContent{Content: []mcp.Content{block}}} {
			if _, err := json.Marshal(result); err == nil {
				t.Errorf("%T accepted %T", result, block)
			}
		}
	}
	var result mcp.CallToolResult
	if err := json.Unmarshal([]byte(`{"content":[{"type":"text","text":"ok","data":{"x":true}}]}`), &result); err != nil {
		t.Fatal(err)
	}
}

func TestNestedToolContentRoundTrip(t *testing.T) {
	const block = `{"type":"tool_result","toolUseId":"a","content":[{"type":"text","text":""},{"type":"image","mimeType":"image/png","data":""},{"type":"resource_link","uri":"urn:doc","name":"","size":0}],"structuredContent":9007199254740993}`
	const input = `{"content":` + block + `,"role":"user"}`
	var msg mcp.SamplingMessage
	if err := json.Unmarshal([]byte(input), &msg); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(msg.Content)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != block {
		t.Errorf("nested content = %s", got)
	}
}

func TestEmbeddedResource(t *testing.T) {
	for _, tt := range []struct {
		rc   *mcp.ResourceContents
		want string // marshaled JSON
	}{
		{
			&mcp.ResourceContents{URI: "u", Text: "t"},
			`{"uri":"u","text":"t"}`,
		},
		{
			&mcp.ResourceContents{URI: "u", MIMEType: "m", Text: "t", Meta: mcp.Meta{"key": json.RawMessage("\"value\"")}},
			`{"uri":"u","mimeType":"m","_meta":{"key":"value"},"text":"t"}`,
		},
		{
			// Text is required by TextResourceContents in the spec, so it must
			// always be present, even when empty.
			&mcp.ResourceContents{URI: "u"},
			`{"uri":"u","text":""}`,
		},
		{
			&mcp.ResourceContents{URI: "u", Blob: []byte{}},
			`{"uri":"u","blob":""}`,
		},
		{
			&mcp.ResourceContents{URI: "u", Blob: []byte{1}},
			`{"uri":"u","blob":"AQ=="}`,
		},
		{
			&mcp.ResourceContents{URI: "u", MIMEType: "m", Blob: []byte{1}, Meta: mcp.Meta{"key": json.RawMessage("\"value\"")}},
			`{"uri":"u","mimeType":"m","blob":"AQ==","_meta":{"key":"value"}}`,
		},
	} {
		data, err := json.Marshal(tt.rc)
		if err != nil {
			t.Fatal(err)
		}
		if got := string(data); got != tt.want {
			t.Errorf("%#v:\ngot  %s\nwant %s", tt.rc, got, tt.want)
		}
		urc := new(mcp.ResourceContents)
		if err := json.Unmarshal(data, urc); err != nil {
			t.Fatal(err)
		}
		// Since Blob is omitempty, the empty slice changes to nil.
		if diff := cmp.Diff(tt.rc, urc); diff != "" {
			t.Errorf("mismatch (-want, +got):\n%s", diff)
		}
	}
}

// TestContentUnmarshal tests that unmarshaling JSON into various Content types
// works correctly, including when the Content fields are initially nil.
func TestContentUnmarshal(t *testing.T) {
	size := mcp.ResourceSize(24)
	tests := []struct {
		name          string
		json          string
		content       mcp.Content
		expectContent mcp.Content
	}{
		{
			name:    "ResourceLink",
			json:    `{"type":"resource_link","mimeType":"text/plain","uri":"https://example.com/resource","name":"Example Resource","title":"A comprehensive example resource","description":"This resource demonstrates all fields","_meta":{"custom":"metadata"},"icons":[{"src":"foobar","mimeType":"image/png","sizes":["48x48"],"theme":"light"}], "size":24,"annotations":{"audience":["user","assistant"],"lastModified":"2025-01-12T15:00:58Z","priority":0.5}}`,
			content: &mcp.ResourceLink{},
			expectContent: &mcp.ResourceLink{
				URI:         "https://example.com/resource",
				Name:        "Example Resource",
				Title:       "A comprehensive example resource",
				Description: "This resource demonstrates all fields",
				MIMEType:    "text/plain",
				Meta:        mcp.Meta{"custom": json.RawMessage(`"metadata"`)},
				Size:        &size,
				Annotations: &mcp.Annotations{Audience: []mcp.Role{"user", "assistant"}, LastModified: "2025-01-12T15:00:58Z", Priority: "0.5"},
				Icons:       []mcp.Icon{{Source: "foobar", MIMEType: "image/png", Sizes: []string{"48x48"}, Theme: mcp.IconThemeLight}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test that unmarshaling doesn't panic on nil Content fields
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("UnmarshalJSON panicked: %v", r)
				}
			}()

			err := json.Unmarshal([]byte(tt.json), tt.content)
			if err != nil {
				t.Errorf("UnmarshalJSON failed: %v", err)
			}

			// Verify that the Content field was properly populated
			if diff := cmp.Diff(tt.expectContent, tt.content); diff != "" {
				t.Errorf("Content is not equal: %v", diff)
			}
		})
	}
}

func TestAnnotationsPriority(t *testing.T) {
	for _, test := range []struct {
		name    string
		in      *mcp.Annotations
		want    string
		wantHas bool
	}{
		{"unset Priority", &mcp.Annotations{}, `{}`, false},
		{"non-zero Priority field", &mcp.Annotations{Priority: "0.5"}, `{"priority":0.5}`, true},
		{"explicit zero", &mcp.Annotations{Priority: "0"}, `{"priority":0}`, true},
		{"explicit one", &mcp.Annotations{Priority: "1"}, `{"priority":1}`, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := json.Marshal(test.in)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != test.want {
				t.Errorf("json.Marshal = %s, want %s", got, test.want)
			}
			if has := test.in.Priority != ""; has != test.wantHas {
				t.Errorf("priority present = %v, want %v", has, test.wantHas)
			}
		})
	}

	for _, test := range []struct {
		in, want string
		wantHas  bool
	}{
		{`{}`, `{}`, false},
		{`{"priority":0}`, `{"priority":0}`, true},
		{`{"priority":0.5}`, `{"priority":0.5}`, true},
		{`{"priority":1}`, `{"priority":1}`, true},
		{
			`{"audience":["user"],"lastModified":"2025-01-12T15:00:58Z","priority":0}`,
			`{"audience":["user"],"lastModified":"2025-01-12T15:00:58Z","priority":0}`,
			true,
		},
	} {
		t.Run(test.in, func(t *testing.T) {
			var a mcp.Annotations
			if err := json.Unmarshal([]byte(test.in), &a); err != nil {
				t.Fatal(err)
			}
			if has := a.Priority != ""; has != test.wantHas {
				t.Errorf("priority present = %v, want %v", has, test.wantHas)
			}
			got, err := json.Marshal(&a)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != test.want {
				t.Errorf("round trip = %s, want %s", got, test.want)
			}
		})
	}

	// An explicit 0 received in content survives re-serialization, as in a
	// gateway that relays tool results.
	for _, content := range []string{
		`{"type":"text","text":"x","annotations":{"priority":0}}`,
		`{"type":"image","mimeType":"image/png","data":"YTFiMmMz","annotations":{"priority":0}}`,
		`{"type":"audio","mimeType":"audio/wav","data":"YTFiMmMz","annotations":{"priority":0}}`,
		`{"type":"resource","resource":{"uri":"file://foo","mimeType":"text","text":"abc"},"annotations":{"priority":0}}`,
		`{"type":"resource_link","uri":"file:///f.txt","name":"f.txt","annotations":{"priority":0}}`,
	} {
		var res mcp.CallToolResult
		if err := json.Unmarshal([]byte(`{"content":[`+content+`]}`), &res); err != nil {
			t.Fatal(err)
		}
		got, err := json.Marshal(res.Content[0])
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != content {
			t.Errorf("content round trip = %s, want %s", got, content)
		}
	}

	var r mcp.Resource
	if err := json.Unmarshal([]byte(`{"uri":"file:///f.txt","name":"f.txt","annotations":{"priority":0}}`), &r); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(&r)
	if err != nil {
		t.Fatal(err)
	}
	if want := `"annotations":{"priority":0}`; !strings.Contains(string(got), want) {
		t.Errorf("resource round trip = %s, want it to contain %s", got, want)
	}
}

func TestAnnotationPriorityPreservesExactRange(t *testing.T) {
	for _, token := range []string{"-0", "0.500000000000000000001", "1e-500", "1.0"} {
		raw := `{"priority":` + token + `}`
		var value mcp.Annotations
		if err := json.Unmarshal([]byte(raw), &value); err != nil {
			t.Fatal(err)
		}
		if got, err := json.Marshal(value); err != nil || string(got) != raw {
			t.Errorf("priority changed: %s -> %s, %v", raw, got, err)
		}
	}
	for _, token := range []string{"1.0000000000000000001", "-1e-500", `"0.5"`, "null", "true"} {
		var value mcp.Annotations
		if err := json.Unmarshal([]byte(`{"priority":`+token+`}`), &value); err == nil {
			t.Errorf("accepted invalid priority %s", token)
		}
	}
}

func TestResourceSizeIsAnExactInteger(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int64
	}{
		{"1.0", 1}, {"1e3", 1000}, {"-0.0", 0}, {"9.223372036854775807e18", 9223372036854775807}, {"-9223372036854775808.0", -9223372036854775808},
	} {
		var reply mcp.CallToolResult
		if err := json.Unmarshal([]byte(`{"content":[{"type":"resource_link","uri":"urn:a","name":"doc","size":`+tc.raw+`}]}`), &reply); err != nil {
			t.Errorf("link size %s: %v", tc.raw, err)
			continue
		}
		link := reply.Content[0].(*mcp.ResourceLink)
		if link.Size == nil || int64(*link.Size) != tc.want {
			t.Errorf("link size %s was lost or changed", tc.raw)
		}
		var resource mcp.Resource
		if err := json.Unmarshal([]byte(`{"size":`+tc.raw+`}`), &resource); err != nil || int64(resource.Size) != tc.want {
			t.Errorf("listed size %s: got %v, %v", tc.raw, resource.Size, err)
		}
	}
	for _, raw := range []string{`"12"`, "null", "1.00000000000000000001", "-1e-500", "9223372036854775808", "-9223372036854775809.0", "1e500"} {
		var reply mcp.CallToolResult
		if err := json.Unmarshal([]byte(`{"content":[{"type":"resource_link","uri":"urn:a","name":"doc","size":`+raw+`}]}`), &reply); err == nil {
			t.Errorf("accepted size %s", raw)
		}
	}
}

func TestAnnotationDateTimes(t *testing.T) {
	for _, stamp := range []string{"2024-02-29T23:59:00Z", "2025-01-01t00:00:00z", "2016-12-31T23:59:60Z", "2017-01-01T00:59:60+01:00"} {
		original := mcp.Annotations{LastModified: stamp}
		data, err := json.Marshal(original)
		if err != nil {
			t.Errorf("lastModified %s: %v", stamp, err)
			continue
		}
		var a mcp.Annotations
		if err := json.Unmarshal(data, &a); err != nil || a.LastModified != stamp {
			t.Errorf("lastModified %s: got %q, %v", stamp, a.LastModified, err)
		}
	}
	for _, stamp := range []string{"2025-02-29T00:00:00Z", "2000-01-01T0:00:00Z", "2000-01-01T00:00:00,001Z", "2000-01-01T00:00:00+24:00", "2000-01-01T00:00:00+23:60", "2000-01-01T00:10:60Z"} {
		var a mcp.Annotations
		if err := json.Unmarshal([]byte(`{"lastModified":"`+stamp+`"}`), &a); err == nil {
			t.Errorf("accepted lastModified %s", stamp)
		}
	}
}
