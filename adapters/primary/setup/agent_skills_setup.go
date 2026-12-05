package setup

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// InstallExpandSkills has one owner per canonical skill and no agent filter.
func InstallExpandSkills(bodies map[string]string) ([]string, error) {
	names := make([]string, 0, len(bodies))
	for name := range bodies {
		names = append(names, name)
	}
	slices.Sort(names)
	var written []string
	for _, name := range names {
		paths, err := InstallAgentSkill(name, bodies[name])
		written = append(written, paths...)
		if err != nil {
			return written, err
		}
	}
	return written, nil
}

// skillTarget describe dónde vive el directorio de habilidades de nivel USUARIO
// de un agente, relativo al HOME.
//
// Es una tabla aparte de globalTargets y no una columna nueva en aquella, y la
// razón importa: globalTargets modela "dónde escribo las instrucciones y el
// envoltorio nativo del método de planificación", con rutas ya entregadas y
// probadas para las features 013 y 021. Esta tabla modela otra cosa —"dónde
// acepta este agente una habilidad completa"— y sus rutas no coinciden.
//
// Las tres rutas están verificadas contra los binarios reales, no contra
// documentación: el binario de Codex contiene `.codex/skills` y `SKILL.md`.
// OpenCode 2.0.32 lee `<dir>/skills` de cada directorio de configuración que
// lista `opencode debug config`: `~/.config/opencode` siempre, y `~/.opencode`
// solo por el walk-up de un proyecto situado bajo el HOME (C-002 del ACR de
// 040). Por eso el destino global es `~/.config/opencode/skills`.
type skillTarget struct {
	agent string
	// dir es la raíz de configuración de usuario del agente, relativa al HOME.
	dir []string
	// skills es el directorio de habilidades, relativo a dir.
	skills []string
}

var skillTargets = []skillTarget{
	{agent: "claude", dir: []string{".claude"}, skills: []string{"skills"}},
	{agent: "codex", dir: []string{".codex"}, skills: []string{"skills"}},
	{agent: "opencode", dir: []string{".config", "opencode"}, skills: []string{"skills"}},
	// Carpeta global documentada de agy: no requiere ninguna entrada en skills.json.
	{agent: "agy", dir: []string{".gemini", "config"}, skills: []string{"skills"}},
}

// legacySkillTargets son destinos que versiones anteriores usaron. La
// instalación retira de ahí las habilidades que ya escribe en su destino
// actual (evita que OpenCode descubra dos copias bajo el HOME) y la
// desinstalación los sigue limpiando.
var legacySkillTargets = []skillTarget{
	{agent: "opencode", dir: []string{".opencode"}, skills: []string{"skills"}},
}

// adversarialReviewSkillName es el nombre del directorio de la habilidad. Debe
// coincidir con el campo `name` de su frontmatter: los agentes emparejan ambos
// al descubrirla.
const adversarialReviewSkillName = "adversarial-consensus-review"

// InstallAgentSkill deposita una habilidad completa en el ámbito de usuario de
// cada agente que exponga un directorio de habilidades.
//
// `agents` filtra a qué agentes se escribe; vacío significa todos. El filtro no
// es un lujo de configuración, es lo que garantiza UN SOLO DUEÑO por archivo:
// `atomic-decomposition` y `constitution` ya llegan a Claude por
// InstallAtomicPlanGlobal e InstallConstitutionWrappers, así que este canal las
// lleva solo a Codex y OpenCode. Dos rutas de código escribiendo el mismo
// archivo es como empiezan las divergencias silenciosas.
//
// El cuerpo se escribe VERBATIM: quien llama es responsable de que incluya su
// frontmatter. Es deliberado — una habilidad es un artefacto completo, y
// reescribirle la cabecera por agente la convertiría en tres artefactos
// distintos que divergirían.
//
// Capa OPCIONAL e idempotente: solo escribe donde el agente ya tiene su
// directorio de configuración —crear ~/.codex para quien no usa Codex sería
// ensuciar su directorio personal— y solo si el contenido difiere del que ya
// está. Devuelve las rutas efectivamente escritas, para poder informarlas.
func InstallAgentSkill(name, body string, agents ...string) ([]string, error) {
	// Un cuerpo ausente degrada sin escribir: un SKILL.md vacío es peor que
	// ninguno — el agente lo descubriría y cargaría una habilidad rota.
	if strings.TrimSpace(body) == "" || strings.TrimSpace(name) == "" {
		return nil, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	content := []byte(body)
	var written []string
	for _, t := range skillTargets {
		if len(agents) > 0 && !slices.Contains(agents, t.agent) {
			continue
		}

		base := filepath.Join(append([]string{home}, t.dir...)...)
		if info, err := os.Stat(base); err != nil || !info.IsDir() {
			continue
		}

		dest := filepath.Join(append(append([]string{base}, t.skills...), name, "SKILL.md")...)
		if previo, err := os.ReadFile(dest); err != nil || string(previo) != string(content) {
			if err := writeManagedFile(dest, content); err != nil {
				return written, err
			}
			written = append(written, dest)
		}
		// Después de SKILL.md, su marca de procedencia (HCD-079). También con
		// SKILL.md al día: repara una marca ausente, obsoleta o corrupta.
		if _, err := writeSkillMark(filepath.Dir(dest), name, content); err != nil {
			return written, err
		}
		// Solo con el destino ya completo se retira la copia antigua.
		if err := removeLegacySkill(home, t.agent, name, content); err != nil {
			return written, err
		}
	}
	return written, nil
}

// removeLegacySkill retira la copia de una habilidad en el destino antiguo
// del agente solo si es, byte a byte, la que gomemory instala y el directorio
// no contiene nada más. Una copia modificada o con archivos auxiliares es de
// la persona y se conserva (B-002 del ACR de 040); nunca se borra en
// recursivo.
func removeLegacySkill(home, agent, name string, content []byte) error {
	for _, t := range legacySkillTargets {
		if t.agent != agent {
			continue
		}
		dir := filepath.Join(append(append(append([]string{home}, t.dir...), t.skills...), name)...)
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 1 || entries[0].Name() != "SKILL.md" || !entries[0].Type().IsRegular() {
			continue
		}
		file := filepath.Join(dir, "SKILL.md")
		if previo, err := os.ReadFile(file); err != nil || string(previo) != string(content) {
			continue
		}
		if err := os.Remove(file); err != nil {
			return err
		}
		if err := os.Remove(dir); err != nil {
			return err
		}
	}
	return nil
}

// InstallAdversarialReviewSkill distribuye la guía de participación en el
// protocolo de revisión adversarial (spec 027, FR-044).
//
// Va a los tres agentes sin filtro: a diferencia de las otras dos habilidades,
// este canal es su único dueño.
//
// La guía es autosuficiente —no depende de las herramientas de gomemory ni de
// que haya memoria persistente—, así que instalarla no promete nada que el
// binario no pueda cumplir hoy. Lo que gomemory añadirá cuando el protocolo
// esté implementado es hacer sus invariantes incumplibles en vez de meramente
// enunciadas.
func InstallAdversarialReviewSkill(body string) ([]string, error) {
	return InstallAgentSkill(adversarialReviewSkillName, body)
}

// defensiveQASkillName es el directorio de la habilidad de auditoría defensiva;
// como el de ACR, debe coincidir con el `name` de su frontmatter.
const defensiveQASkillName = "defensive-qa-audit"

// InstallDefensiveQASkill distribuye la auditoría defensiva multilenguaje por
// el mismo canal que la revisión adversarial. A diferencia de esa guía, esta
// sí nombra herramientas de gomemory (memorias previas, grafo, save_memory),
// pero siempre como capacidad opcional: sin ellas la auditoría sigue completa.
func InstallDefensiveQASkill(body string) ([]string, error) {
	return InstallAgentSkill(defensiveQASkillName, body)
}

// dataIntensiveDesignSkillName es el directorio de la habilidad de diseño y
// revisión de sistemas de datos (HCD-078); coincide con el `name` del frontmatter.
const dataIntensiveDesignSkillName = "data-intensive-design"

// InstallDataIntensiveDesignSkill distribuye el método de diseño y revisión de
// sistemas de datos por el mismo canal y con el mismo ámbito que la auditoría
// defensiva: es un método de trabajo del usuario, no configuración de un repo.
func InstallDataIntensiveDesignSkill(body string) ([]string, error) {
	return InstallAgentSkill(dataIntensiveDesignSkillName, body)
}

// atomicPlanSkillFrontmatter y constitutionSkillFrontmatter son las cabeceras
// que necesitan las dos habilidades ya existentes para ser descubiertas. Su
// texto replica el que globalTargets/constitutionWrappers ya usan para Claude:
// misma habilidad, misma descripción, distinto agente.
const atomicPlanSkillFrontmatter = "---\n" +
	"name: atomic-decomposition\n" +
	"description: Descompone una solicitud grande, multi-paso o de resultado incierto en tareas atómicas verificables antes de planificar. Úsala en modo plan.\n" +
	"---\n\n"

const constitutionSkillFrontmatter = "---\n" +
	"name: constitution\n" +
	"description: Aplica la constitución técnica vigente del proyecto, servida desde la memoria de gomemory. Úsala antes de decidir stack, capas o convenciones.\n" +
	"---\n\n"

// InstallExistingSkillsForAgents lleva a Codex y OpenCode las dos habilidades
// que hasta ahora solo alcanzaban a Claude Code.
//
// El hueco que cierra es real y estaba abierto desde las features 013 y 021:
// gomemory escribía habilidades ÚNICAMENTE en `.claude/skills/`, y su tabla de
// canales declaraba que Codex "no expone un formato propio de comandos o
// habilidades". Esa afirmación era cierta cuando se escribió y dejó de serlo
// sin que nada avisara — el informe de estado seguía en verde porque nadie
// comprobaba una celda declarada no aplicable.
//
// Claude queda deliberadamente fuera del filtro: ya recibe ambas por su vía
// propia, hacia las mismas rutas. Ver InstallAgentSkill sobre el dueño único.
func InstallExistingSkillsForAgents(planMethod, constitutionBody string) ([]string, error) {
	var written []string

	if strings.TrimSpace(planMethod) != "" {
		p, err := InstallAgentSkill("atomic-decomposition",
			atomicPlanSkillFrontmatter+strings.TrimSpace(planMethod)+"\n", "codex", "opencode", "agy")
		written = append(written, p...)
		if err != nil {
			return written, err
		}
	}

	// La constitución SÍ incluye a Claude, y la diferencia con la línea de
	// arriba no es un descuido. InstallConstitutionWrappers es de ámbito de
	// PROYECTO: escribe en `<root>/.claude/skills/`, no en `~/.claude/skills/`.
	// La ruta global de Claude no tenía dueño, así que dejarla fuera aquí
	// habría dado a Codex y OpenCode una cobertura global que Claude —el agente
	// mejor soportado— no tendría. Esa asimetría la introduciría este mismo
	// cambio, así que se paga aquí y no se hereda.
	if strings.TrimSpace(constitutionBody) != "" {
		p, err := InstallAgentSkill("constitution",
			constitutionSkillFrontmatter+strings.TrimSpace(constitutionBody)+"\n")
		written = append(written, p...)
		if err != nil {
			return written, err
		}
	}

	return written, nil
}

// ConstitutionSkillBody expone el cuerpo compartido de la constitución para que
// el paquete cli pueda pasarlo a InstallExistingSkillsForAgents sin duplicarlo.
func ConstitutionSkillBody() string { return constitutionWrapperBody }

// socraticaSkillName coincide con el `name` del frontmatter de la habilidad.
const socraticaSkillName = "socratica"

// socraticaWrapperTarget es un envoltorio de comando fino: solo nombra la
// habilidad y el modo, nunca copia su cuerpo (research R2). Se escribe si
// existe dir, la raíz de configuración del agente relativa al HOME.
type socraticaWrapperTarget struct {
	agent   string
	dir     []string
	file    []string
	wrapper string
}

// Claude Code ya invoca toda habilidad como /<name>, así que solo necesita los
// envoltorios de /socratic-q y /socratica-hu (modo specify, feature 042);
// OpenCode necesita los tres. Codex no expone un directorio de comandos
// verificado (research R2): usa la habilidad con «$socratica prepara para
// speckit-specify: …» o con lenguaje natural.
var socraticaWrapperTargets = []socraticaWrapperTarget{
	{agent: "claude", dir: []string{".claude"}, file: []string{"commands", "socratic-q.md"}, wrapper: "socratic-q.md"},
	{agent: "claude", dir: []string{".claude"}, file: []string{"commands", "socratica-hu.md"}, wrapper: "socratica-hu.md"},
	{agent: "opencode", dir: []string{".config", "opencode"}, file: []string{"commands", "socratica.md"}, wrapper: "socratica.md"},
	{agent: "opencode", dir: []string{".config", "opencode"}, file: []string{"commands", "socratic-q.md"}, wrapper: "socratic-q.md"},
	{agent: "opencode", dir: []string{".config", "opencode"}, file: []string{"commands", "socratica-hu.md"}, wrapper: "socratica-hu.md"},
}

// InstallSocraticaSkill distribuye la habilidad socratica por el canal común y
// sus envoltorios de comando, con las mismas garantías: solo donde el agente
// ya tiene su directorio y solo si el contenido difiere. wrappers se indexa
// por nombre de archivo (socratica.md, socratic-q.md, socratica-hu.md).
func InstallSocraticaSkill(body string, wrappers map[string]string) ([]string, error) {
	written, err := InstallAgentSkill(socraticaSkillName, body)
	if err != nil || strings.TrimSpace(body) == "" {
		return written, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return written, err
	}
	for _, t := range socraticaWrapperTargets {
		content := wrappers[t.wrapper]
		if strings.TrimSpace(content) == "" {
			continue
		}
		base := filepath.Join(append([]string{home}, t.dir...)...)
		if info, err := os.Stat(base); err != nil || !info.IsDir() {
			continue
		}
		dest := filepath.Join(append([]string{base}, t.file...)...)
		// Antes de comparar: leer seguiría el enlace y lo daría por instalado.
		if err := rechazarEnlace(dest); err != nil {
			return written, err
		}
		if previo, err := os.ReadFile(dest); err == nil && string(previo) == content {
			continue
		}
		if err := writeWrapperFile(dest, []byte(content)); err != nil {
			return written, err
		}
		written = append(written, dest)
	}
	return written, nil
}

// writeWrapperFile rechaza un envoltorio simbólico, que os.WriteFile truncaría,
// pero admite una carpeta commands enlazada a dotfiles: es un layout habitual y
// el rename ocurre dentro de su destino real. La escritura es atómica.
func writeWrapperFile(dest string, data []byte) error {
	if err := rechazarEnlace(dest); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return WriteConfigFile(dest, data)
}

func rechazarEnlace(dest string) error {
	if info, err := os.Lstat(dest); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s es un enlace simbólico: gomemory no escribe a través de él", dest)
	}
	return nil
}

// writeManagedFile escribe un archivo que gomemory gestiona dentro de la
// configuración de un agente. Rechaza un destino o una carpeta contenedora
// simbólicos, como copyFileOrDir: os.WriteFile seguiría el enlace y truncaría
// el archivo apuntado. La escritura es atómica (WriteConfigFile).
func writeManagedFile(dest string, data []byte) error {
	dir := filepath.Dir(dest)
	for _, p := range []string{dir, dest} {
		if info, err := os.Lstat(p); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%s es un enlace simbólico: gomemory no escribe a través de él", p)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return WriteConfigFile(dest, data)
}
