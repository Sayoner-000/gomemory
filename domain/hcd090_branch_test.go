package domain

import (
	"strings"
	"testing"
)

// HCD-090: los consejos git de la ceremonia citan sus argumentos para el
// shell, no usan ramas no aptas y censuran lo que muestran.

const hcd090Secret = "AKIAABCDEFGHIJKLMNOP" // patrón sintético de clave AWS

// hcd090Fragments devuelve el contenido de cada par de comillas invertidas y
// falla si el número de comillas invertidas no es want.
func hcd090Fragments(t *testing.T, msg string, want int) []string {
	t.Helper()
	if got := strings.Count(msg, "`"); got != want {
		t.Fatalf("comillas invertidas = %d, want %d: %s", got, want, msg)
	}
	parts := strings.Split(msg, "`")
	var frags []string
	for i := 1; i < len(parts); i += 2 {
		frags = append(frags, parts[i])
	}
	return frags
}

func TestHCD090ShellQuote(t *testing.T) {
	cases := map[string]string{
		"":                   `''`,
		"abc":                `'abc'`,
		"a b;c":              `'a b;c'`,
		"a'b":                `'a'"'"'b'`,
		`a\b`:                `'a'"\\"'b'`,
		`x\`:                 `'x'"\\"''`,
		`$(id) "q" ` + "`x`": `'$(id) "q" ` + "`x`'",
	}
	for in, want := range cases {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHCD090SuggestedBranchSlug(t *testing.T) {
	ok := Unit{ID: "HCD-001", Slug: "guardado-pierde-datos-2", Kind: KindFix}
	if got := SuggestedBranch(ok); got != "bugfix/HCD-001-guardado-pierde-datos-2" {
		t.Fatalf("slug válido: got %q", got)
	}
	for _, slug := range []string{"x;y", "$(id)", "Mayus", "a b", "a/b", "../x", "a`b", "ñandú", "a'b"} {
		u := Unit{ID: "HCD-001", Slug: slug, Kind: KindFix}
		if got := SuggestedBranch(u); got != "bugfix/HCD-001" {
			t.Errorf("slug %q: got %q, want bugfix/HCD-001", slug, got)
		}
	}
}

func TestHCD090SafeBranch(t *testing.T) {
	for _, b := range []string{"main", "feature/x", "bugfix/HCD-090-a.b_c", "release/1.2"} {
		if !IsSafeBranchName(b) {
			t.Errorf("%q debería ser apta", b)
		}
	}
	for _, b := range []string{"", "-x", "--receive-pack=x", "+main", "a..b", "a b", "a$(x)", "a`b", "ñ", "a;b", "a'b", `a\b`, "a\nb", "feat/" + hcd090Secret, " main"} {
		if IsSafeBranchName(b) {
			t.Errorf("%q no debería ser apta", b)
		}
	}
}

func TestHCD090CloseCommitAdvice(t *testing.T) {
	unit := func(title string) Unit {
		return Unit{ID: "HCD-001", Slug: "s", Kind: KindFix, Title: title}
	}
	apt := GitState{Repo: true, Branch: "feature/x"}

	t.Run("título con metacaracteres en rama apta", func(t *testing.T) {
		title := `x";touch${IFS}M;#`
		msg := CloseCommitAdvice(unit(title), apt, nil)
		frags := hcd090Fragments(t, msg, 4)
		wantCommit := `git commit -m 'fix(hcd): HCD-001 x";touch${IFS}M;#'`
		if frags[0] != wantCommit || frags[1] != "git push -u origin 'feature/x'" {
			t.Fatalf("fragmentos = %q", frags)
		}
	})

	t.Run("título cotidiano con comillas dobles", func(t *testing.T) {
		frags := hcd090Fragments(t, CloseCommitAdvice(unit(`Arreglar "doctor"`), apt, nil), 4)
		if frags[0] != `git commit -m 'fix(hcd): HCD-001 Arreglar "doctor"'` {
			t.Fatalf("commit = %q", frags[0])
		}
	})

	t.Run("título con comilla invertida, simple y barra invertida", func(t *testing.T) {
		frags := hcd090Fragments(t, CloseCommitAdvice(unit("a`b'c\\"), apt, nil), 4)
		want := `git commit -m 'fix(hcd): HCD-001 a'"'"'b'"'"'c'"\\"''`
		if frags[0] != want {
			t.Fatalf("commit = %q, want %q", frags[0], want)
		}
	})

	t.Run("título censurado", func(t *testing.T) {
		msg := CloseCommitAdvice(unit("T <private>SYNTH-0001</private> "+hcd090Secret), apt, nil)
		if strings.Contains(msg, "SYNTH-0001") || strings.Contains(msg, hcd090Secret) {
			t.Fatalf("el consejo filtra datos censurables: %s", msg)
		}
		for _, f := range hcd090Fragments(t, msg, 4) {
			if !strings.HasPrefix(f, "git ") {
				t.Fatalf("fragmento que no es git: %q", f)
			}
		}
	})

	for _, branch := range []string{"feat/$(touch M)", "-x", "--receive-pack=touch M", "+main", "", "main", "feat/" + hcd090Secret, "a`b"} {
		t.Run("rama no usable "+branch, func(t *testing.T) {
			msg := CloseCommitAdvice(unit("T"), GitState{Repo: true, Branch: branch}, nil)
			frags := hcd090Fragments(t, msg, 4)
			if frags[0] != "git switch -c 'bugfix/HCD-001-s' && git commit -m 'fix(hcd): HCD-001 T'" {
				t.Fatalf("commit = %q", frags[0])
			}
			if frags[1] != "git push -u origin 'bugfix/HCD-001-s'" {
				t.Fatalf("push = %q", frags[1])
			}
			if branch != "" && branch != "main" && strings.Contains(msg, branch) {
				t.Fatalf("el consejo menciona la rama no apta: %s", msg)
			}
		})
	}

	if got := CloseCommitAdvice(unit("T"), GitState{}, nil); got != "" {
		t.Fatalf("sin git no hay consejo: %q", got)
	}
}

func TestHCD090BranchWarning(t *testing.T) {
	u := Unit{ID: "HCD-001", Slug: "s", Kind: KindFix}
	msg := BranchWarning(u, GitState{Repo: true, Branch: "main"}, nil)
	frags := hcd090Fragments(t, msg, 2)
	if frags[0] != "git switch -c 'bugfix/HCD-001-s'" || !strings.Contains(msg, "«main»") {
		t.Fatalf("aviso = %s", msg)
	}
	dirtyMsg := BranchWarning(u, GitState{Repo: true, Branch: "main", Dirty: true}, nil)
	hcd090Fragments(t, dirtyMsg, 2)
	if !strings.Contains(dirtyMsg, "sin guardar") || strings.Contains(dirtyMsg, "git stash") {
		t.Fatalf("dirty warning = %q", dirtyMsg)
	}

	bad := Unit{ID: "HCD-001", Slug: "x;y", Kind: KindFix}
	if frags = hcd090Fragments(t, BranchWarning(bad, GitState{Repo: true, Branch: "main"}, nil), 2); frags[0] != "git switch -c 'bugfix/HCD-001'" {
		t.Fatalf("slug inválido: %q", frags[0])
	}

	for _, branch := range []string{"rel`x$(y)", "feat/" + hcd090Secret} {
		msg := BranchWarning(u, GitState{Repo: true, Branch: branch}, []string{branch})
		if msg == "" {
			t.Fatalf("%q protegida debe avisar", branch)
		}
		hcd090Fragments(t, msg, 2)
		if strings.Contains(msg, branch) || strings.Contains(msg, hcd090Secret) || !strings.Contains(msg, "rama protegida actual") {
			t.Fatalf("aviso con rama no apta: %s", msg)
		}
	}
}

func TestHCD090ProtectedEditWarning(t *testing.T) {
	if msg := HCDProtectedBranchEditWarning("main"); !strings.Contains(msg, "«main»") {
		t.Fatalf("rama apta: %s", msg)
	}
	for _, branch := range []string{"rel`x$(y)", "feat/" + hcd090Secret} {
		msg := HCDProtectedBranchEditWarning(branch)
		if strings.Contains(msg, branch) || strings.Contains(msg, hcd090Secret) || !strings.Contains(msg, "rama protegida actual") {
			t.Fatalf("aviso con rama no apta: %s", msg)
		}
	}
}
