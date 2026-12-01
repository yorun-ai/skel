package typescript

import "testing"

func TestImportPathStripsSourceVersion(t *testing.T) {
	for _, path := range []string{"@demo/user", "@demo/user@workspace:*", "@demo/user@1.2.3"} {
		if got, err := importPath(path); err != nil || got != "@demo/user" {
			t.Fatalf("importPath(%q) = %q, %v", path, got, err)
		}
	}
	if _, err := importPath("@demo/user@"); err == nil {
		t.Fatal("expected missing version error")
	}
}
