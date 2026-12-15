package typescript

import "testing"

func TestWithoutComments(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"{\"a\": 1}":                                         "{\"a\": 1}",
		"{\n  // note\n  \"a\": [1, 2,],\n}":                 "{\n  \n  \"a\": [1, 2]\n}",
		"{\"url\": \"https://x/*y*/\", /* gone */ \"b\": 2}": "{\"url\": \"https://x/*y*/\",  \"b\": 2}",
		"{\"q\": \"say \\\"// not a comment\\\"\"}":          "{\"q\": \"say \\\"// not a comment\\\"\"}",
	}

	for in, want := range tests {
		if got := string(withoutComments([]byte(in))); got != want {
			t.Errorf("withoutComments(%q) = %q, want %q", in, got, want)
		}
	}
}
