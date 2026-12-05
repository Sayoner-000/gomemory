package setup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"mem/version"
)

const cuerpoMarcado = "---\nname: prueba-marca\ndescription: Skill de prueba.\n---\n\n# Prueba\n"

func hashDe(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// carpetaDeSkill crea dir/<nombre>/SKILL.md con cuerpo y, si marca no es nil,
// la marca con ese contenido literal.
func carpetaDeSkill(t *testing.T, base, nombre, cuerpo string, marca *string) string {
	t.Helper()
	dir := filepath.Join(base, nombre)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(cuerpo), 0o644); err != nil {
		t.Fatal(err)
	}
	if marca != nil {
		if err := os.WriteFile(filepath.Join(dir, ".gomemory-skill.json"), []byte(*marca), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func texto(s string) *string { return &s }

// HCD-079 C-07: SkillMarkIntact es la implementación de referencia de «copia
// íntegra de mem». Cada regla del contrato tiene su caso; pi-gomemory replica
// esta tabla en su lector.
func TestSkillMarkIntact(t *testing.T) {
	base := t.TempDir()
	h := hashDe(cuerpoMarcado)
	marca := func(campos string) *string { return texto("{" + campos + "}\n") }
	valida := `"schema":1,"skill":"s","mem_version":"2.65.0","sha256":"` + h + `"`
	casos := []struct {
		nombre string
		cuerpo string
		marca  *string
		quiere bool
	}{
		{"íntegra", cuerpoMarcado, marca(valida), true},
		{"íntegra con campo desconocido", cuerpoMarcado, marca(valida + `,"futuro":true`), true},
		{"íntegra sin mem_version", cuerpoMarcado, marca(`"schema":1,"skill":"s","sha256":"` + h + `"`), true},
		{"íntegra con mem_version de otro tipo", cuerpoMarcado, marca(`"schema":1,"skill":"s","mem_version":265,"sha256":"` + h + `"`), true},
		{"sin marca", cuerpoMarcado, nil, false},
		{"marca ilegible", cuerpoMarcado, texto(`{"schema":1,`), false},
		{"marca que no es objeto", cuerpoMarcado, texto(`[1]`), false},
		{"marca de más de 4 KiB", cuerpoMarcado, marca(valida + `,"relleno":"` + strings.Repeat("x", 4<<10) + `"`), false},
		{"schema ausente", cuerpoMarcado, marca(`"skill":"s","sha256":"` + h + `"`), false},
		{"schema en cadena", cuerpoMarcado, marca(`"schema":"1","skill":"s","sha256":"` + h + `"`), false},
		{"schema 1.0", cuerpoMarcado, marca(`"schema":1.0,"skill":"s","sha256":"` + h + `"`), true},
		{"schema 1e0", cuerpoMarcado, marca(`"schema":1e0,"skill":"s","sha256":"` + h + `"`), true},
		{"schema casi 1", cuerpoMarcado, marca(`"schema":1.00000000000000001,"skill":"s","sha256":"` + h + `"`), false},
		{"schema 2", cuerpoMarcado, marca(`"schema":2,"skill":"s","sha256":"` + h + `"`), false},
		{"skill de otra carpeta", cuerpoMarcado, marca(`"schema":1,"skill":"otra","sha256":"` + h + `"`), false},
		{"sha256 en mayúsculas", cuerpoMarcado, marca(`"schema":1,"skill":"s","sha256":"` + strings.ToUpper(h) + `"`), false},
		{"sha256 corto", cuerpoMarcado, marca(`"schema":1,"skill":"s","sha256":"` + h[:10] + `"`), false},
		{"SKILL.md editada", cuerpoMarcado + "edición\n", marca(valida), false},
	}
	for i, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			padre := filepath.Join(base, string(rune('a'+i)))
			dir := carpetaDeSkill(t, padre, "s", c.cuerpo, c.marca)
			if got := SkillMarkIntact(dir); got != c.quiere {
				t.Fatalf("SkillMarkIntact = %v, se esperaba %v", got, c.quiere)
			}
		})
	}

	// SKILL.md enlazada a otro archivo: el hash se calcula sobre su contenido.
	// Carpeta enlazada: no íntegra.
	if runtime.GOOS != "windows" {
		dotfile := filepath.Join(base, "dotfiles", "plan.md")
		_ = os.MkdirAll(filepath.Dir(dotfile), 0o755)
		_ = os.WriteFile(dotfile, []byte(cuerpoMarcado), 0o644)
		dir := filepath.Join(base, "enlace", "s")
		_ = os.MkdirAll(dir, 0o755)
		_ = os.Symlink(dotfile, filepath.Join(dir, "SKILL.md"))
		_ = os.WriteFile(filepath.Join(dir, ".gomemory-skill.json"), []byte("{"+valida+"}\n"), 0o644)
		if !SkillMarkIntact(dir) {
			t.Error("SKILL.md enlazada con hash correcto debe ser íntegra")
		}
		enlazada := filepath.Join(base, "carpeta-enlazada")
		_ = os.MkdirAll(enlazada, 0o755)
		if err := os.Symlink(dir, filepath.Join(enlazada, "s")); err != nil {
			t.Fatal(err)
		}
		if SkillMarkIntact(filepath.Join(enlazada, "s")) {
			t.Error("una carpeta de skill enlazada no es íntegra")
		}
	}
}

// HCD-079 C-08: reinstalar sin cambios no escribe nada; con SKILL.md correcta
// y la marca ausente, obsoleta o corrupta, se repara solo la marca, sin
// informarla como skill escrita.
func TestSkillMark_Idempotencia(t *testing.T) {
	home := homeFalso(t, ".claude")
	dir := filepath.Join(home, ".claude", "skills", "prueba-marca")
	marca := filepath.Join(dir, ".gomemory-skill.json")
	if _, err := InstallAgentSkill("prueba-marca", cuerpoMarcado); err != nil {
		t.Fatal(err)
	}
	vigente, _ := os.ReadFile(marca)

	if escritos, err := InstallAgentSkill("prueba-marca", cuerpoMarcado); err != nil || len(escritos) != 0 {
		t.Fatalf("reinstalar sin cambios escribió %v (err=%v)", escritos, err)
	}
	for nombre, estropear := range map[string]func(){
		"ausente": func() { _ = os.Remove(marca) },
		"obsoleta": func() {
			_ = os.WriteFile(marca, []byte(strings.Replace(string(vigente), version.Version, "0.0.1", 1)), 0o644)
		},
		"corrupta": func() { _ = os.WriteFile(marca, []byte("{"), 0o644) },
	} {
		estropear()
		escritos, err := InstallAgentSkill("prueba-marca", cuerpoMarcado)
		if err != nil || len(escritos) != 0 {
			t.Fatalf("%s: la reparación no debe informarse como skill escrita: %v (err=%v)", nombre, escritos, err)
		}
		if data, _ := os.ReadFile(marca); string(data) != string(vigente) {
			t.Fatalf("%s: marca no reparada: %q", nombre, data)
		}
	}
	if !SkillMarkIntact(dir) {
		t.Fatal("tras reparar, la copia debe ser íntegra")
	}
}

// HCD-079 C-08 y C-09: writeGlobalWrapper deja la marca de atomic-decomposition
// en Claude, la repara aunque el contenido no cambie, y con SKILL.md enlazada a
// un dotfile la marca va en la carpeta de skills y el hash sigue el enlace.
// El envoltorio de OpenCode (commands/*.md) no es una SKILL.md: no lleva marca.
func TestSkillMark_AtomicPlanClaude(t *testing.T) {
	home := homeFalso(t, ".claude", filepath.Join(".config", "opencode"))
	dir := filepath.Join(home, ".claude", "skills", "atomic-decomposition")
	if _, err := InstallAtomicPlanGlobal(metodoDePrueba); err != nil {
		t.Fatal(err)
	}
	if !SkillMarkIntact(dir) {
		t.Fatal("atomic-decomposition de Claude debe quedar con marca íntegra")
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "opencode", "commands", ".gomemory-skill.json")); err == nil {
		t.Fatal("el envoltorio de OpenCode no debe llevar marca")
	}

	_ = os.Remove(filepath.Join(dir, ".gomemory-skill.json"))
	if escritos, err := InstallAtomicPlanGlobal(metodoDePrueba); err != nil || len(escritos) != 0 {
		t.Fatalf("reparar la marca no debe informarse: %v (err=%v)", escritos, err)
	}
	if !SkillMarkIntact(dir) {
		t.Fatal("la marca ausente debe repararse aunque SKILL.md no cambie")
	}

	if runtime.GOOS != "windows" {
		skill := filepath.Join(dir, "SKILL.md")
		contenido, _ := os.ReadFile(skill)
		dotfile := filepath.Join(home, "dotfiles", "plan.md")
		_ = os.MkdirAll(filepath.Dir(dotfile), 0o755)
		_ = os.WriteFile(dotfile, []byte("versión antigua\n"), 0o644)
		_ = os.Remove(skill)
		if err := os.Symlink(dotfile, skill); err != nil {
			t.Fatal(err)
		}
		if _, err := InstallAtomicPlanGlobal(metodoDePrueba); err != nil {
			t.Fatal(err)
		}
		if data, _ := os.ReadFile(dotfile); string(data) != string(contenido) {
			t.Fatalf("el destino del enlace no se actualizó: %q", data)
		}
		if !SkillMarkIntact(dir) {
			t.Fatal("con SKILL.md enlazada la marca debe quedar en la carpeta de skills e íntegra")
		}
	}
}

// HCD-079 C-06: cada skill que instala InstallAgentSkill lleva junto a su
// SKILL.md la marca .gomemory-skill.json del contrato, en una línea, y la marca
// no se informa como ruta escrita.
func TestSkillMark_SeEscribeConLaSkill(t *testing.T) {
	agentes := []string{".claude", ".codex", filepath.Join(".config", "opencode")}
	home := homeFalso(t, agentes...)

	escritos, err := InstallAgentSkill("prueba-marca", cuerpoMarcado)
	if err != nil {
		t.Fatalf("InstallAgentSkill: %v", err)
	}
	if len(escritos) != 3 {
		t.Fatalf("escritos = %v, se esperaban solo las 3 SKILL.md", escritos)
	}
	want := map[string]any{
		"schema": float64(1), "skill": "prueba-marca",
		"mem_version": version.Version, "sha256": hashDe(cuerpoMarcado),
	}
	for _, agente := range agentes {
		p := filepath.Join(home, agente, "skills", "prueba-marca", ".gomemory-skill.json")
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("%s: falta la marca: %v", agente, err)
		}
		if strings.Count(string(data), "\n") != 1 || !strings.HasSuffix(string(data), "\n") {
			t.Errorf("%s: la marca debe ser una línea con salto final: %q", agente, data)
		}
		var got map[string]any
		if err := json.Unmarshal(data, &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: marca = %s, se esperaba %v (err=%v)", agente, data, want, err)
		}
	}
}
