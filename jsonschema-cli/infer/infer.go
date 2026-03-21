// Package infer provides functionality to infer a JSON Schema (draft 2020-12)
// from a given Go value (typically an unmarshaled JSON structure).
//
// It dynamically traverses maps, slices, and primitive types to construct
// a corresponding jsonschema.Schema. It also attempts to deduce "required"
// fields by calculating the intersection of keys when multiple objects are
// present in an array.
package infer

import (
	"sort"

	"github.com/google/jsonschema-go/jsonschema"
)

func Infer(v any) *jsonschema.Schema {
	switch v := v.(type) {
	case map[string]any:
		s := &jsonschema.Schema{
			Type:       "object",
			Properties: make(map[string]*jsonschema.Schema),
		}
		var req []string
		for k, val := range v {
			s.Properties[k] = Infer(val)
			req = append(req, k)
		}
		if len(req) > 0 {
			sort.Strings(req)
			s.Required = req
		}
		return s
	case []any:
		s := &jsonschema.Schema{
			Type: "array",
		}
		if len(v) > 0 {
			var itemSchema *jsonschema.Schema
			for _, item := range v {
				if itemSchema == nil {
					itemSchema = Infer(item)
				} else {
					itemSchema = Merge(itemSchema, Infer(item))
				}
			}
			s.Items = itemSchema
		}
		return s
	case string:
		return &jsonschema.Schema{Type: "string"}
	case float64:
		if v == float64(int64(v)) {
			return &jsonschema.Schema{Type: "integer"}
		}
		return &jsonschema.Schema{Type: "number"}
	case bool:
		return &jsonschema.Schema{Type: "boolean"}
	case nil:
		return &jsonschema.Schema{Type: "null"}
	default:
		return &jsonschema.Schema{}
	}
}

// Merge combines two JSON Schemas into one.
func Merge(s1, s2 *jsonschema.Schema) *jsonschema.Schema {
	if s1 == nil {
		return s2
	}
	if s2 == nil {
		return s1
	}

	s := &jsonschema.Schema{}

	// Merge Types
	types := make(map[string]bool)
	if s1.Type != "" {
		types[s1.Type] = true
	}
	for _, t := range s1.Types {
		types[t] = true
	}
	if s2.Type != "" {
		types[s2.Type] = true
	}
	for _, t := range s2.Types {
		types[t] = true
	}

	if types["integer"] && types["number"] {
		delete(types, "integer")
	}

	var typeList []string
	for t := range types {
		typeList = append(typeList, t)
	}
	sort.Strings(typeList)
	if len(typeList) == 1 {
		s.Type = typeList[0]
	} else if len(typeList) > 1 {
		s.Types = typeList
	}

	// Merge Properties
	if len(s1.Properties) > 0 || len(s2.Properties) > 0 {
		s.Properties = make(map[string]*jsonschema.Schema)
		for k, p1 := range s1.Properties {
			s.Properties[k] = Merge(p1, s2.Properties[k])
		}
		for k, p2 := range s2.Properties {
			if _, ok := s1.Properties[k]; !ok {
				s.Properties[k] = p2
			}
		}
	}

	// Merge Required
	if s1.Required != nil && s2.Required != nil {
		reqMap := make(map[string]bool)
		for _, r := range s1.Required {
			reqMap[r] = true
		}
		var req []string
		for _, r := range s2.Required {
			if reqMap[r] {
				req = append(req, r)
			}
		}
		if len(req) > 0 {
			sort.Strings(req)
			s.Required = req
		}
	}

	// Merge Items
	if s1.Items != nil || s2.Items != nil {
		s.Items = Merge(s1.Items, s2.Items)
	}

	return s
}
