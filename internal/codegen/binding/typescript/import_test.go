package typescript

import "testing"

func TestSplitImport(t *testing.T) {
	for spec, wantVersion := range map[string]string{"@demo/user": "", "@demo/user@workspace:*": "workspace:*", "@demo/user@1.2.3": "1.2.3"} {
		name, version, err := splitImport(spec)
		if err != nil || name != "@demo/user" || version != wantVersion {
			t.Fatalf("splitImport(%q) = %q, %q, %v", spec, name, version, err)
		}
	}
	if _, _, err := splitImport("@demo/user@"); err == nil {
		t.Fatal("expected missing version error")
	}
}
