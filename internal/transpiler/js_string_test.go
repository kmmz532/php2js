package transpiler

import "testing"

func TestJSStringLiteralEscapesSpecialCharacters(t *testing.T) {
	value := "dir/'quoted'\\file.php"
	got := jsStringLiteral(value)
	want := "\"" + "dir/'quoted'\\\\file.php" + "\""
	if got != want {
		t.Fatalf("jsStringLiteral(%q) = %q, want %q", value, got, want)
	}
}
