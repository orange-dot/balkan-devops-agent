package profile

import "testing"

func TestResolveBuiltins(t *testing.T) {
	for _, name := range []string{"local", "pr", "ci", "strict"} {
		t.Run(name, func(t *testing.T) {
			p, err := Resolve(name)
			if err != nil {
				t.Fatalf("Resolve() error = %v", err)
			}
			if p.Name != name {
				t.Fatalf("Name = %q, want %q", p.Name, name)
			}
		})
	}
}

func TestResolveUnknown(t *testing.T) {
	if _, err := Resolve("missing"); err == nil {
		t.Fatal("Resolve() expected error")
	}
}
