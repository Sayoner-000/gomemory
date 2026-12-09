package cli

import (
	"context"
	"debug/buildinfo"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"mem/domain"
)

// localCopyVersionTimeout acota la identificación de una copia local: un
// ejecutable que no responde nunca bloquea un hook (R2 de la feature 034).
const localCopyVersionTimeout = 2 * time.Second

// localCopy es un ejecutable `mem` dentro de un proyecto.
type localCopy struct {
	Path    string
	Version string
}

// identifyLocalCopy devuelve la copia de gomemory del proyecto, si la hay. Solo
// cuenta un archivo regular (no un enlace ni un directorio) cuya salida de
// `version` es "gomemory <semver>": cualquier otro `mem` es de la persona y no
// se toca (FR-003).
func identifyLocalCopy(root string) (localCopy, bool) {
	path := filepath.Join(root, memBinaryName())
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return localCopy{}, false
	}
	v, ok := identifyVersion(path)
	if !ok {
		return localCopy{}, false
	}
	return localCopy{Path: path, Version: v}, true
}

// retireLocalCopy retira la copia de gomemory del proyecto cuando hay un
// binario global distinto. Sin global la copia es la instalación legítima
// (FR-002) y se conserva. Best-effort: quien llama desde un hook ignora el
// error (FR-004).
func retireLocalCopy(root, global string) (localCopy, bool, error) {
	if global == "" {
		return localCopy{}, false, nil
	}
	c, ok := identifyLocalCopy(root)
	if !ok {
		return localCopy{}, false, nil
	}
	gi, err := os.Stat(global)
	if err != nil {
		return localCopy{}, false, nil
	}
	if ci, err := os.Stat(c.Path); err != nil || os.SameFile(gi, ci) {
		return localCopy{}, false, nil
	}
	// La copia puede ser el ejecutable en curso (`./mem update`): en Windows no
	// se borra en uso y removeBinaryFile la aparta.
	self, _ := os.Executable()
	if err := removeBinaryFile(c.Path, self); err != nil {
		return c, false, err
	}
	return c, true, nil
}

// retiredNotice es el aviso visible de una retirada (FR-004a).
func retiredNotice(c localCopy, global string) string {
	v := "?"
	if gv, ok := identifyVersion(global); ok {
		v = gv
	}
	return "Se retiró " + c.Path + " (v" + c.Version + "); ahora se usa el global v" + v + " (" + global + ")"
}

// identifyVersion identifica un binario de gomemory y devuelve su versión (sin
// "v"). Si el ejecutable es un binario Go de gomemory con versión inyectada en
// -ldflags (releases), la lee desde debug/buildinfo sin lanzar subproceso. Si
// es una compilación local sin -ldflags, ya verificada como mem/infrastructure,
// consulta `<bin> version` y reintenta una sola vez si el primer arranque en
// frío vence el plazo (p. ej. escaneo inicial en Windows). Cualquier otro
// ejecutable solo se acepta si responde "gomemory <semver>" dentro del plazo,
// sin reintentos (HCD-098).
func identifyVersion(bin string) (string, bool) {
	return identifyVersionWith(bin, probeVersionByExec)
}

func identifyVersionWith(bin string, execProbe func(string) (version string, ok bool, timedOut bool)) (string, bool) {
	v, isGoMemory := identifyVersionFromBuildInfo(bin)
	if isGoMemory && v != "" {
		return v, true
	}
	v, ok, timedOut := execProbe(bin)
	if ok {
		return v, true
	}
	if isGoMemory && timedOut {
		v, ok, _ = execProbe(bin)
		return v, ok
	}
	return "", false
}

func identifyVersionFromBuildInfo(bin string) (string, bool) {
	info, err := buildinfo.ReadFile(bin)
	if err != nil || info.Path != "mem/infrastructure" || info.Main.Path != "mem" {
		return "", false
	}
	for _, s := range info.Settings {
		if s.Key == "-ldflags" {
			if v, ok := parseVersionFromLDFlags(s.Value); ok {
				return v, true
			}
		}
	}
	return "", true
}

func parseVersionFromLDFlags(flags string) (string, bool) {
	const targetPrefix = "mem/version.Version="
	fields := strings.Fields(flags)
	for i := 0; i < len(fields); i++ {
		var arg string
		switch {
		case fields[i] == "-X" && i+1 < len(fields):
			i++
			arg = fields[i]
		case strings.HasPrefix(fields[i], "-X="):
			arg = strings.TrimPrefix(fields[i], "-X=")
		default:
			continue
		}
		arg = strings.Trim(arg, `'"`)
		rest, ok := strings.CutPrefix(arg, targetPrefix)
		if !ok {
			continue
		}
		if _, ok := domain.ParseVersion(rest); !ok {
			return "", false
		}
		return strings.TrimPrefix(rest, "v"), true
	}
	return "", false
}

func probeVersionByExec(bin string) (string, bool, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), localCopyVersionTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "version")
	cmd.WaitDelay = 100 * time.Millisecond
	out, err := cmd.Output()
	if err != nil {
		return "", false, errors.Is(ctx.Err(), context.DeadlineExceeded)
	}
	rest, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "gomemory ")
	if !ok {
		return "", false, false
	}
	if _, ok := domain.ParseVersion(rest); !ok {
		return "", false, false
	}
	return strings.TrimPrefix(rest, "v"), true, false
}
