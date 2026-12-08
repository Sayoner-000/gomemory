package setup

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"mem/domain"
)

const gitlabReleaseSkillName = "gitlab-release"
const gitlabReleaseSkillFile = "SKILL.md"

func gitlabReleaseSkillRel(t skillTarget) string {
	return filepath.Join(append(append(append([]string{}, t.dir...), t.skills...), gitlabReleaseSkillName)...)
}

// InstallGitlabReleaseSkill sigue el ámbito de las demás skills globales,
// pero no adopta copias sin marca, ni siquiera si coinciden byte a byte.
func InstallGitlabReleaseSkill(body string) ([]string, error) {
	if strings.TrimSpace(body) == "" {
		return nil, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	content := []byte(body)
	var written []string
	var failures []error
	for _, target := range skillTargets {
		if _, err := gitlabReleaseSkillDirInfo(root, filepath.Join(target.dir...)); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				failures = append(failures, err)
			}
			continue
		}
		if conflict := gitlabReleaseLegacyConflict(root, target.agent); conflict != nil {
			failures = append(failures, conflict)
			continue
		}
		rel := gitlabReleaseSkillRel(target)
		changed, err := installGitlabReleaseSkillAt(root, rel, content)
		if changed {
			written = append(written, filepath.Join(home, rel, gitlabReleaseSkillFile))
		}
		if err != nil {
			failures = append(failures, err)
		}
	}
	return written, errors.Join(failures...)
}

func gitlabReleaseLegacyConflict(root *os.Root, agent string) error {
	for _, target := range legacySkillTargets {
		if target.agent != agent {
			continue
		}
		rel := gitlabReleaseSkillRel(target)
		dir, err := openGitlabReleaseSkillDir(root, rel)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		_, managed := gitlabReleaseSkillDigest(dir)
		_ = dir.Close()
		if !managed {
			return gitlabReleaseMigrationRequired(rel)
		}
	}
	return nil
}

func gitlabReleaseMigrationRequired(rel string) error {
	return fmt.Errorf("%s contiene una copia no gestionada; se conserva y requiere migración explícita", rel)
}

func installGitlabReleaseSkillAt(root *os.Root, rel string, content []byte) (bool, error) {
	dir, err := openGitlabReleaseSkillDir(root, rel)
	fresh := errors.Is(err, os.ErrNotExist)
	if fresh {
		if err := root.MkdirAll(filepath.Dir(rel), 0o755); err != nil {
			return false, err
		}
		if err := root.Mkdir(rel, 0o755); err != nil {
			return false, err
		}
		dir, err = openGitlabReleaseSkillDir(root, rel)
	}
	if err != nil {
		return false, err
	}
	defer dir.Close()
	want := sha256.Sum256(content)
	if !fresh {
		digest, managed := gitlabReleaseSkillDigest(dir)
		if !managed {
			return false, gitlabReleaseMigrationRequired(rel)
		}
		if digest.body == hex.EncodeToString(want[:]) {
			mark := skillMarkContent(gitlabReleaseSkillName, content)
			sum := sha256.Sum256(mark)
			if digest.mark != sum {
				return false, writeGitlabReleaseSkillFile(dir, skillMarkFile, mark)
			}
			return false, nil
		}
	}
	if err := writeGitlabReleaseSkillFile(dir, gitlabReleaseSkillFile, content); err != nil {
		return false, err
	}
	return true, writeGitlabReleaseSkillFile(dir, skillMarkFile, skillMarkContent(gitlabReleaseSkillName, content))
}

func writeGitlabReleaseSkillFile(dir *os.Root, name string, data []byte) error {
	tmp := ".gitlab-release-" + rand.Text()
	file, err := dir.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer dir.Remove(tmp)
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return dir.Rename(tmp, name)
}

// GitlabReleaseSkillRemoval vincula el paso de retirada al directorio y a la
// procedencia que existían al construir el inventario.
type GitlabReleaseSkillRemoval struct {
	Path   string
	Remove func() error
}

func GitlabReleaseSkillRemovals(home string) []GitlabReleaseSkillRemoval {
	var out []GitlabReleaseSkillRemoval
	for _, targets := range [][]skillTarget{skillTargets, legacySkillTargets} {
		for _, target := range targets {
			rel := gitlabReleaseSkillRel(target)
			if remove := planGitlabReleaseSkillRemoval(home, rel); remove != nil {
				out = append(out, GitlabReleaseSkillRemoval{Path: filepath.Join(home, rel), Remove: remove})
			}
		}
	}
	return out
}

func planGitlabReleaseSkillRemoval(home, rel string) func() error {
	root, err := os.OpenRoot(home)
	if err != nil {
		return nil
	}
	defer root.Close()
	dir, err := openGitlabReleaseSkillDir(root, rel)
	if err != nil {
		return nil
	}
	defer dir.Close()
	info, err := dir.Stat(".")
	provenance, valid := gitlabReleaseSkillDigest(dir)
	if err != nil || !valid {
		return nil
	}
	return func() error { return removeGitlabReleaseSkill(home, rel, info, provenance) }
}

func removeGitlabReleaseSkill(home, rel string, expected os.FileInfo, provenance gitlabReleaseProvenance) error {
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer root.Close()
	dir, err := openGitlabReleaseSkillDir(root, rel)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer dir.Close()
	info, err := dir.Stat(".")
	actual, valid := gitlabReleaseSkillDigest(dir)
	if err != nil || !os.SameFile(expected, info) || !valid || actual != provenance {
		return fmt.Errorf("%s se conserva: cambió la procedencia desde el inventario", rel)
	}
	if err := dir.Remove(gitlabReleaseSkillFile); err != nil {
		return err
	}
	if err := dir.Remove(skillMarkFile); err != nil {
		return err
	}
	entries, err := dir.Open(".")
	if err != nil {
		return err
	}
	_, readErr := entries.Readdirnames(1)
	if err := entries.Close(); err != nil {
		return err
	}
	if readErr == nil {
		return nil // conserva archivos auxiliares
	}
	if !errors.Is(readErr, io.EOF) {
		return readErr
	}
	current, err := gitlabReleaseSkillDirInfo(root, rel)
	if err != nil || !os.SameFile(expected, current) {
		return fmt.Errorf("%s se conserva: cambió el directorio desde el inventario", rel)
	}
	return root.Remove(rel)
}

// os.Root confina las operaciones al HOME y, luego, a la carpeta abierta de la
// skill. Lstat rechaza también enlaces cuyo destino quedaría dentro del HOME.
func openGitlabReleaseSkillDir(root *os.Root, rel string) (*os.Root, error) {
	if !filepath.IsLocal(rel) || filepath.Base(rel) != gitlabReleaseSkillName {
		return nil, fmt.Errorf("ruta de %s fuera del destino de skills", gitlabReleaseSkillName)
	}
	info, err := gitlabReleaseSkillDirInfo(root, rel)
	if err != nil {
		return nil, err
	}
	dir, err := root.OpenRoot(rel)
	if err != nil {
		return nil, err
	}
	opened, err := dir.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		_ = dir.Close()
		return nil, fmt.Errorf("cambió el directorio de %s", gitlabReleaseSkillName)
	}
	return dir, nil
}

func gitlabReleaseSkillDirInfo(root *os.Root, rel string) (os.FileInfo, error) {
	var info os.FileInfo
	var prefix string
	for _, component := range strings.Split(filepath.Clean(rel), string(filepath.Separator)) {
		prefix = filepath.Join(prefix, component)
		var err error
		info, err = root.Lstat(prefix)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s no es un directorio real de skills", prefix)
		}
	}
	return info, nil
}

func openGitlabReleaseRegular(dir *os.Root, name string) (*os.File, error) {
	info, err := dir.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s no es un archivo regular", name)
	}
	file, err := dir.Open(name)
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		_ = file.Close()
		return nil, fmt.Errorf("cambió el archivo %s", name)
	}
	return file, nil
}

type gitlabReleaseProvenance struct {
	body string
	mark [sha256.Size]byte
}

// El contrato de HCD-079 se conserva. Para decidir si esta skill se puede
// actualizar o retirar, la versión de la marca debe además ser reconocible.
func gitlabReleaseSkillDigest(dir *os.Root) (gitlabReleaseProvenance, bool) {
	var none gitlabReleaseProvenance
	mark, err := openGitlabReleaseRegular(dir, skillMarkFile)
	if err != nil {
		return none, false
	}
	defer mark.Close()
	data, err := io.ReadAll(io.LimitReader(mark, skillMarkMaxBytes+1))
	if err != nil || len(data) > skillMarkMaxBytes {
		return none, false
	}
	var fields map[string]json.RawMessage
	var name, version, sum string
	if json.Unmarshal(data, &fields) != nil || !esUnoExacto(fields["schema"]) ||
		json.Unmarshal(fields["skill"], &name) != nil || name != gitlabReleaseSkillName ||
		json.Unmarshal(fields["sha256"], &sum) != nil || !hexMinusculas64(sum) ||
		json.Unmarshal(fields["mem_version"], &version) != nil {
		return none, false
	}
	if _, ok := domain.ParseVersion(version); !ok {
		return none, false
	}
	body, err := openGitlabReleaseRegular(dir, gitlabReleaseSkillFile)
	if err != nil {
		return none, false
	}
	defer body.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, body); err != nil || sum != hex.EncodeToString(hash.Sum(nil)) {
		return none, false
	}
	return gitlabReleaseProvenance{body: sum, mark: sha256.Sum256(data)}, true
}
