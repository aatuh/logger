package security

// SchemaAllowlist filters log data based on allowed fields
type SchemaAllowlist struct {
	AllowedFields []string
}

func NewSchemaAllowlist(fields ...string) *SchemaAllowlist {
	return &SchemaAllowlist{
		AllowedFields: fields,
	}
}

// FilterMap filters a map based on the schema allowlist.
//
// Parameters:
//   - data: The data map to filter.
//
// Returns:
//   - map[string]any: The filtered data map.
func (s *SchemaAllowlist) FilterMap(data map[string]any) map[string]any {
	if len(s.AllowedFields) == 0 {
		return data // No restrictions
	}

	filtered := make(map[string]any)
	for k, v := range data {
		if s.isAllowed(k) {
			filtered[k] = v
		}
	}

	return filtered
}

// isAllowed checks if a field name is in the allowlist
func (s *SchemaAllowlist) isAllowed(field string) bool {
	for _, allowed := range s.AllowedFields {
		if field == allowed {
			return true
		}
	}
	return false
}
