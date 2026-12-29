package mcpserver

import "github.com/google/jsonschema-go/jsonschema"

func objectSchema(properties map[string]*jsonschema.Schema, required ...string) *jsonschema.Schema {
	return &jsonschema.Schema{
		Type:                 "object",
		Properties:           properties,
		Required:             required,
		AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
	}
}

func startRoundInputSchema() *jsonschema.Schema {
	return objectSchema(map[string]*jsonschema.Schema{
		"session_id": {Type: "string"},
		"artifacts": {
			Type:     "array",
			MinItems: jsonschema.Ptr(1),
			Items: objectSchema(map[string]*jsonschema.Schema{
				"path": {
					Type:        "string",
					MinLength:   jsonschema.Ptr(1),
					Description: "readable file, absolute or relative to the directory containing mercurius.yaml.",
				},
				"name": {
					Type:        "string",
					MinLength:   jsonschema.Ptr(1),
					MaxLength:   jsonschema.Ptr(64),
					Description: "optional snapshot filename, defaults to the source filename. unique within the round. ascii letters, digits, '.', '_', '-' and internal spaces only. cannot start with '_' or equal '.' or '..'.",
				},
			}, "path"),
		},
	}, "session_id", "artifacts")
}

func collectRoundInputSchema() *jsonschema.Schema {
	return objectSchema(map[string]*jsonschema.Schema{
		"session_id":   {Type: "string"},
		"round_number": {Type: "integer", Minimum: jsonschema.Ptr(1.0)},
	}, "session_id")
}

func recordRoundNotesInputSchema() *jsonschema.Schema {
	return objectSchema(map[string]*jsonschema.Schema{
		"session_id": {
			Type:        "string",
			Description: "the session id returned by open_session.",
		},
		"round_number": {
			Type:        "integer",
			Minimum:     jsonschema.Ptr(1.0),
			Description: "the round number whose notes are being recorded.",
		},
		"commentary": {
			Type:        "string",
			Description: "free-form markdown commentary for the round. it replaces any earlier commentary, and omitting it clears it.",
		},
		"decisions": {
			Type:        "array",
			Description: "the round's complete set of decisions. it replaces any earlier set, and omitting it clears them.",
			Items: objectSchema(map[string]*jsonschema.Schema{
				"ref": {
					Type:        "string",
					Description: "the reviewer finding id this decision is about (a concern, question, or advisory id from the round).",
				},
				"disposition": {
					Type:        "string",
					Enum:        []any{"fixed", "rejected", "deferred"},
					Description: "how the finding was handled: 'fixed' (addressed in the artifacts), 'rejected' (declined, e.g. out of scope), or 'deferred' (acknowledged, to be handled later).",
				},
				"note": {
					Type:        "string",
					Description: "optional note explaining the decision.",
				},
			}, "ref", "disposition"),
		},
	}, "session_id", "round_number")
}

func sessionIDInputSchema() *jsonschema.Schema {
	return objectSchema(map[string]*jsonschema.Schema{
		"session_id": {Type: "string"},
	}, "session_id")
}
