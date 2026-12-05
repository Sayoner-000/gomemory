package setup

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"

	"mem/version"
)

// skillMarkFile es la marca de procedencia que gomemory deja junto a cada
// SKILL.md que instala en el HOME (HCD-079). Con ella un lector —pi-gomemory—
// distingue una copia íntegra de mem de una editada, ajena o de otra versión.
// El contrato completo está en hcd/HCD-079-*.md.
const skillMarkFile = ".gomemory-skill.json"

// skillMarkMaxBytes es lo máximo que un lector acepta leer de una marca.
const skillMarkMaxBytes = 4 << 10

// skillMark es el contenido de la marca, schema 1. El orden de los campos es el
// de la línea que se escribe.
type skillMark struct {
	Schema     int    `json:"schema"`
	Skill      string `json:"skill"`
	MemVersion string `json:"mem_version"`
	SHA256     string `json:"sha256"`
}

// skillMarkContent es la marca de la skill name con contenido content: un
// objeto JSON en una línea más salto de línea.
func skillMarkContent(name string, content []byte) []byte {
	sum := sha256.Sum256(content)
	data, _ := json.Marshal(skillMark{Schema: 1, Skill: name, MemVersion: version.Version, SHA256: hex.EncodeToString(sum[:])})
	return append(data, '\n')
}

// SkillMarkIntact dice si dir —la carpeta de una skill en un directorio de
// skills de un agente— es una copia íntegra de mem según el contrato de
// HCD-079: la carpeta no es un enlace; la marca existe, no supera 4 KiB y es un
// objeto JSON; schema es el número 1; skill es el nombre de la carpeta; y
// sha256 son 64 hexadecimales en minúsculas iguales al hash del contenido
// actual de SKILL.md (leído a través del enlace, si lo es). mem_version no
// interviene en la integridad. Es la implementación de referencia del lector.
func SkillMarkIntact(dir string) bool {
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return false
	}
	path := filepath.Join(dir, skillMarkFile)
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() > skillMarkMaxBytes {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var campos map[string]json.RawMessage
	if json.Unmarshal(data, &campos) != nil {
		return false
	}
	if !esUnoExacto(campos["schema"]) {
		return false
	}
	var skill, sum string
	if json.Unmarshal(campos["skill"], &skill) != nil || skill != filepath.Base(dir) {
		return false
	}
	if json.Unmarshal(campos["sha256"], &sum) != nil || !hexMinusculas64(sum) {
		return false
	}
	content, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return false
	}
	actual := sha256.Sum256(content)
	return sum == hex.EncodeToString(actual[:])
}

// esUnoExacto dice si raw es un número JSON de valor exactamente 1 (1, 1.0,
// 1e0). Con float64, 1.00000000000000001 redondearía a 1 y pasaría.
func esUnoExacto(raw json.RawMessage) bool {
	// Se decodifica a un valor genérico: decodificar en json.Number aceptaría
	// también la cadena "1", que el contrato rechaza.
	var v any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if d.Decode(&v) != nil {
		return false
	}
	n, esNumero := v.(json.Number)
	if !esNumero {
		return false
	}
	r, ok := new(big.Rat).SetString(n.String())
	return ok && r.Cmp(big.NewRat(1, 1)) == 0
}

func hexMinusculas64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// writeSkillMark deja en dir la marca de la skill name con contenido content.
// Una carpeta que es un enlace simbólico no recibe marca: el contrato la trata
// como no íntegra. Devuelve si escribió algo; la marca nunca se informa como
// skill escrita.
func writeSkillMark(dir, name string, content []byte) (bool, error) {
	if info, err := os.Lstat(dir); err != nil || info.Mode()&os.ModeSymlink != 0 {
		return false, nil
	}
	want := skillMarkContent(name, content)
	path := filepath.Join(dir, skillMarkFile)
	if previo, err := os.ReadFile(path); err == nil && string(previo) == string(want) {
		return false, nil
	}
	return true, writeManagedFile(path, want)
}
