package mcpserver

import "testing"

func TestStrArg(t *testing.T) {
	args := map[string]any{
		"text":   "hello",
		"blank":  "",
		"number": float64(3),
		"flag":   true,
		"null":   nil,
	}
	if got := strArg(args, "text", "fallback"); got != "hello" {
		t.Fatalf("strArg text = %q", got)
	}
	if got := strArg(args, "missing", "fallback"); got != "fallback" {
		t.Fatalf("strArg missing = %q", got)
	}
	if got := strArg(args, "blank", "fallback"); got != "fallback" {
		t.Fatalf("strArg blank = %q", got)
	}
	if got := strArg(args, "number", "fallback"); got != "3" {
		t.Fatalf("strArg number = %q", got)
	}
	if got := strArg(args, "flag", "fallback"); got != "true" {
		t.Fatalf("strArg flag = %q", got)
	}
	if got := strArg(args, "null", "fallback"); got != "fallback" {
		t.Fatalf("strArg null = %q", got)
	}
	if got := strArg(nil, "text", "fallback"); got != "fallback" {
		t.Fatalf("strArg nil map = %q", got)
	}
}

func TestIntArg(t *testing.T) {
	args := map[string]any{
		"number": float64(7),
		"text":   "12",
		"junk":   "abc",
	}
	if got := intArg(args, "number", 1); got != 7 {
		t.Fatalf("intArg number = %d", got)
	}
	if got := intArg(args, "text", 1); got != 12 {
		t.Fatalf("intArg text = %d", got)
	}
	if got := intArg(args, "junk", 1); got != 1 {
		t.Fatalf("intArg junk = %d", got)
	}
	if got := intArg(args, "missing", 42); got != 42 {
		t.Fatalf("intArg missing = %d", got)
	}
}

func TestBoolArg(t *testing.T) {
	args := map[string]any{"yes": true, "no": false, "text": "true", "num": float64(1)}
	if !boolArg(args, "yes", false) {
		t.Fatal("boolArg yes should be true")
	}
	if boolArg(args, "no", true) {
		t.Fatal("boolArg no should be false")
	}
	if !boolArg(args, "text", false) {
		t.Fatal("boolArg text should be true")
	}
	if !boolArg(args, "num", false) {
		t.Fatal("boolArg num should be true")
	}
	if !boolArg(args, "missing", true) {
		t.Fatal("boolArg missing should use the fallback")
	}
}

func TestToolSpecsAreUniqueAndComplete(t *testing.T) {
	specs := toolSpecs()
	if len(specs) == 0 {
		t.Fatal("no tool specs")
	}
	seen := map[string]bool{}
	for _, spec := range specs {
		if spec.name == "" {
			t.Fatal("tool without a name")
		}
		if spec.desc == "" {
			t.Fatalf("%s has no description", spec.name)
		}
		if seen[spec.name] {
			t.Fatalf("duplicate tool %s", spec.name)
		}
		seen[spec.name] = true
		if spec.op == "" && spec.handler == nil {
			t.Fatalf("%s has neither an op nor a handler", spec.name)
		}
		if spec.op != "" && spec.handler != nil {
			t.Fatalf("%s has both an op and a handler", spec.name)
		}
	}
}

func TestToolSpecArguments(t *testing.T) {
	for _, spec := range toolSpecs() {
		for _, arg := range spec.args {
			if arg.name == "" {
				t.Fatalf("%s has an unnamed argument", spec.name)
			}
			switch arg.kind {
			case "string", "number", "boolean":
			default:
				t.Fatalf("%s argument %s has unknown kind %q", spec.name, arg.name, arg.kind)
			}
		}
	}
}
