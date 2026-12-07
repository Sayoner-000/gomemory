package domain

import "testing"

func TestHCD089SuggestedBranch(t *testing.T) {
	cases := []struct {
		kind Kind
		want string
	}{
		{KindFeature, "feature/HCD-089-rama-de-trabajo"},
		{KindEvolution, "feature/HCD-089-rama-de-trabajo"},
		{KindFix, "bugfix/HCD-089-rama-de-trabajo"},
		{KindTechnical, "chore/HCD-089-rama-de-trabajo"},
	}
	for _, c := range cases {
		u := Unit{ID: "HCD-089", Slug: "rama-de-trabajo", Kind: c.kind}
		if got := SuggestedBranch(u); got != c.want {
			t.Errorf("%s: got %q, want %q", c.kind, got, c.want)
		}
	}
	if got := SuggestedBranch(Unit{ID: "HCD-090", Kind: KindFix}); got != "bugfix/HCD-090" {
		t.Errorf("sin slug: got %q", got)
	}
}

func TestHCD089IsProtectedBranch(t *testing.T) {
	if !IsProtectedBranch("main", nil) || !IsProtectedBranch("master", nil) || !IsProtectedBranch("develop", nil) {
		t.Fatal("sin configuración deben protegerse main, master y develop")
	}
	if IsProtectedBranch("feature/x", nil) {
		t.Fatal("una rama de trabajo no está protegida")
	}
	custom := []string{"trunk", " release "}
	if !IsProtectedBranch("trunk", custom) || !IsProtectedBranch("release", custom) {
		t.Fatal("la lista del proyecto manda")
	}
	if IsProtectedBranch("main", custom) {
		t.Fatal("con lista propia, main deja de estar protegida")
	}
	if IsProtectedBranch("", nil) {
		t.Fatal("HEAD separado (rama vacía) no es protegida")
	}
}
