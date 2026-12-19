package domain

import (
	"path"
	"strings"
)

func destructiveVerdict(toks []string) (RuleAction, string) {
	switch toks[0] {
	case deepSubstitution:
		return RuleBlock, "sustituciones demasiado anidadas para analizarlas"
	case unresolvedOutput:
		return RuleBlock, "la salida de printf que se ejecuta no se puede calcular sin ejecutarla"
	case "rm":
		if hasFlag(toks[1:], 'r', "--recursive") && hasFlag(toks[1:], 'f', "--force") {
			return RuleBlock, "borrado recursivo forzado (rm -rf)"
		}
		if hasFlag(toks[1:], 'R', "--recursive") && hasFlag(toks[1:], 'f', "--force") {
			return RuleBlock, "borrado recursivo forzado (rm -rf)"
		}
	case "git":
		sub, rest := gitSubcommandArgs(toks[1:])
		switch sub {
		case "reset":
			if contains(rest, "--hard") {
				return RuleBlock, "git reset --hard descarta cambios sin confirmar"
			}
		case "push":
			refs := gitPushRefspecs(rest)
			for _, a := range rest {
				if a == "--force" || a == "-f" || a == "--mirror" || (isShortFlags(a) && strings.ContainsRune(a, 'f')) {
					return RuleBlock, "git push --force reescribe el historial remoto"
				}
			}
			// `+ref` fuerza esa actualización igual que --force (C-007).
			for _, r := range refs {
				if strings.HasPrefix(r, "+") {
					return RuleBlock, "git push +ref reescribe el historial remoto"
				}
			}
			for _, a := range rest {
				if a == "--force-with-lease" || strings.HasPrefix(a, "--force-with-lease=") {
					return RuleWarn, "git push --force-with-lease reescribe el historial remoto"
				}
			}
			for _, r := range refs {
				if len(r) > 1 && strings.HasPrefix(r, ":") {
					return RuleWarn, "git push :rama borra la rama remota"
				}
			}
			if contains(rest, "--delete") || hasFlag(rest, 'd', "") {
				return RuleWarn, "git push --delete borra la rama remota"
			}
		case "checkout":
			// `git checkout .`, `-- ./` o `HEAD -- :/` restauran todo el árbol
			// desde el índice o un commit (C-009). `git checkout -` cambia de rama.
			for _, a := range rest {
				if a != "--" && wholeTreePathspec(a) {
					return RuleBlock, "git checkout -- . descarta todos los cambios del árbol"
				}
			}
		case "restore":
			// --staged solo deshace el indexado; el árbol se toca sin él o
			// con --worktree explícito (H-06).
			staged := hasFlag(rest, 'S', "--staged")
			worktree := hasFlag(rest, 'W', "--worktree")
			if staged && !worktree {
				break
			}
			for _, a := range rest {
				if wholeTreePathspec(a) {
					return RuleBlock, "git restore . descarta los cambios sin confirmar del árbol de trabajo"
				}
			}
		case "clean":
			// -f basta para borrar los archivos sin seguimiento; -n o
			// --dry-run solo los listan.
			if hasFlag(rest, 'f', "--force") && !hasFlag(rest, 'n', "--dry-run") {
				return RuleBlock, "git clean -f borra archivos sin seguimiento"
			}
		}
	}
	return RuleAllow, ""
}

// hasFlag reconoce una opción corta (sola o agrupada: -rf) o su forma larga.
func hasFlag(args []string, short rune, long string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if long != "" && a == long {
			return true
		}
		if isShortFlags(a) && strings.ContainsRune(a, short) {
			return true
		}
	}
	return false
}

func isShortFlags(a string) bool {
	return len(a) > 1 && a[0] == '-' && a[1] != '-'
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// wholeTreePathspec dice si una ruta de git abarca todo el árbol: `.`,
// `./`, `*`, `:/` y sus variantes con magia de pathspec.
func wholeTreePathspec(a string) bool {
	switch strings.TrimSuffix(strings.TrimSuffix(a, "*"), "/") {
	case "", ".", ":", ":(top)", ":(top).", ":/.":
		return a != ""
	}
	return path.Clean(a) == "."
}

// gitPushRefspecs devuelve los argumentos posicionales de git push tras el
// remoto (los refspecs), saltando las opciones que llevan valor aparte.
func gitPushRefspecs(args []string) []string {
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			pos = append(pos, args[i+1:]...)
			i = len(args)
		case a == "-o" || a == "--push-option" || a == "--repo" || a == "--receive-pack" || a == "--exec":
			i++
		case strings.HasPrefix(a, "-") && a != "-":
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) > 0 {
		pos = pos[1:]
	}
	return pos
}

// gitSubcommandArgs devuelve el subcomando de git y sus argumentos.
func gitSubcommandArgs(args []string) (string, []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-C" || a == "-c" || a == "--git-dir" || a == "--work-tree" || a == "--namespace" || a == "--super-prefix" || a == "--config-env" {
			i++
			continue
		}
		if strings.HasPrefix(a, "-") {
			continue
		}
		return a, args[i+1:]
	}
	return "", nil
}
