package transpiler

import "encoding/json"

// jsStringLiteral encodes a Go string as a JavaScript string literal.
func jsStringLiteral(value string) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}
