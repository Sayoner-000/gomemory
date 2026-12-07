package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const MemDir = ".memory"
const DbName = "mem.db"

const Now = "datetime('now', '-5 hours')"

// nowZone es el marco horario de Now. Una marca escrita con Now solo se
// compara bien en Go si se formatea o se lee en esta zona: con time.Local, una
// máquina fuera de UTC−5 desplazaba la comparación varias horas.
var nowZone = time.FixedZone("UTC-5", -5*60*60)

// formatNowTime formatea t como lo escribe Now.
func formatNowTime(t time.Time) string {
	return t.In(nowZone).Format("2006-01-02 15:04:05")
}

// parseNowTime lee una marca escrita con Now. Un valor ausente o ilegible
// produce el cero.
func parseNowTime(v sql.NullString) time.Time {
	if !v.Valid || v.String == "" {
		return time.Time{}
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", v.String, nowZone)
	if err != nil {
		return time.Time{}
	}
	return t
}

// FindRoot resuelve la identidad del proyecto activo. Ya no exige que
// `.memory/` exista en el cwd o en algún padre: delega en FindProjectRoot,
// que usa el git root (o el cwd si no hay `.git`) como identidad. Se
// mantiene el nombre por compatibilidad con el resto del código, que la
// sigue usando para decir "dónde estoy parado", no "dónde ya se instaló".
func FindRoot() (string, error) {
	return FindProjectRoot()
}

// EnsureDir prepara el proyecto para usarse: crea su directorio en el store
// global (init perezoso — nunca falla por ausencia de instalación previa),
// migra un `.memory/mem.db` legado si lo encuentra, y mantiene `.memory/`
// dentro del árbol del proyecto para los archivos auxiliares que siguen
// viviendo ahí (marcador de sesión de hooks, `context.md` — ver
// specs/005-global-mcp-store/data-model.md, alcance de esta feature).
func EnsureDir(root string) error {
	key := ProjectKey(root)

	globalDir, err := GlobalProjectDir(key)
	if err != nil {
		return err
	}
	if err := migrateLegacyIfPresent(root, key); err != nil {
		return err
	}
	// 0700: solo el usuario propietario debe poder leer/escribir el store
	// global (specs/009-mitigacion-riesgos, Historia de Usuario 2 — hardening
	// de permisos, segunda mitigación junto a RedactSecrets).
	//
	// MkdirAll no corrige un directorio existente: los creados antes del
	// hardening siguen en 0755 (C-001 de acr_ad72cce1), y un hook que creó
	// .memory antes que este Init lo deja igual, con context.md (0644)
	// legible por otros usuarios. El Chmod impone el 0700 en cada arranque.
	if err := os.MkdirAll(globalDir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(globalDir, 0o700); err != nil {
		return err
	}

	memDir := filepath.Join(root, MemDir)
	if err := os.MkdirAll(memDir, 0o700); err != nil {
		return err
	}
	return os.Chmod(memDir, 0o700)
}

// DbPath devuelve la ruta del mem.db de un proyecto en el store global. Solo
// puede fallar si no se puede resolver el directorio de datos del usuario
// (sin $HOME/$USERPROFILE: un entorno ya roto para casi cualquier
// herramienta), caso en el que se prefiere fallar rápido antes que fingir
// una ruta local que rompería el aislamiento del store global.
func DbPath(root string) string {
	path, err := GlobalDbPath(ProjectKey(root))
	if err != nil {
		panic(fmt.Sprintf("gomemory: no se pudo resolver el store global: %v", err))
	}
	return path
}

// Open abre (y migra el esquema de) el mem.db de un proyecto en el store
// global. Llama a EnsureDir primero: el directorio destino puede no existir
// todavía (init perezoso, FR-003) y sql.Open nunca crea directorios, solo
// archivos dentro de uno ya existente.
func Open(root string) (*sql.DB, error) {
	if err := EnsureDir(root); err != nil {
		return nil, fmt.Errorf("preparar directorio del proyecto: %w", err)
	}

	return openDBFile(DbPath(root))
}

// OpenByKey abre la base de un proyecto del almacén global solo con su clave,
// sin conocer su ruta en disco: la desinstalación exporta así los proyectos
// anteriores al registro de rutas (feature 034, R12). Una base inexistente es
// ausencia esperada: nil, nil.
func OpenByKey(key string) (*sql.DB, error) {
	path, err := GlobalDbPath(key)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, nil
	}
	return openDBFile(path)
}

func openDBFile(path string) (*sql.DB, error) {
	// _txlock=immediate: todas las transacciones del paquete escriben, y varias
	// leen antes (el dedup de insertMemory). Con BEGIN diferido, en WAL SQLite no
	// invoca el busy handler al promover la lectura a escritura y el perdedor de
	// una carrera recibe SQLITE_BUSY pese al busy_timeout (acr_c1622428, C-002).
	//
	// busy_timeout va ANTES que journal_mode: los pragmas se aplican en orden, y
	// pasar una base nueva a WAL pide un bloqueo exclusivo. Con el orden inverso,
	// dos procesos que abrían a la vez un almacén recién creado (hooks duplicados
	// en el primer arranque) hacían fallar a uno con SQLITE_BUSY (feature 035).
	// SQLite crea -wal y -shm con el modo del archivo principal: crearlo antes
	// con 0600 evita que nazcan con el umask local (H-05, auditoría 2026-10-16).
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
		_ = f.Close()
	}
	db, err := sql.Open("sqlite", sqliteDSN(path, esperaOcupadaMs))
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := migrateWithRetry(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	// El driver sqlite no expone un modo de creación de archivo: se endurece
	// explícitamente a 0600 tras abrir (idempotente sobre una BD ya existente).
	// Endurecer permisos es deseable, pero no debe impedir abrir una BD ya
	// utilizable cuando el filesystem no permite chmod (p. ej. read-only).
	// Las bases anteriores pueden traer -wal/-shm más abiertos.
	for _, f := range []string{path, path + "-wal", path + "-shm"} {
		_ = os.Chmod(f, 0o600)
	}
	return db, nil
}

// migrateWithRetry reintenta la migración ante SQLITE_BUSY. En una base recién
// creada, dos procesos que migran a la vez (hooks duplicados en el primer
// arranque) escalan el bloqueo al mismo tiempo; SQLite lo trata como posible
// interbloqueo y no aplica busy_timeout, así que uno fallaba al instante. La
// migración es idempotente (IF NOT EXISTS, addColumnIfMissing): reintentar es
// seguro. Tope total ≈ 5 s, el mismo que busy_timeout (feature 035).
func migrateWithRetry(db *sql.DB) error {
	var err error
	for attempt := 0; attempt < 50; attempt++ {
		if err = migrate(db); err == nil || !isSQLiteBusy(err) {
			return err
		}
		time.Sleep(time.Duration(50+attempt*2) * time.Millisecond)
	}
	return err
}

func isSQLiteBusy(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "SQLITE_BUSY") || strings.Contains(msg, "database is locked")
}

// Init es un alias de Open: se conserva por compatibilidad con callers que
// documentan la intención de "primera inicialización", aunque desde el
// init perezoso ambos hacen exactamente lo mismo.
func Init(root string) (*sql.DB, error) {
	return Open(root)
}

// 11: code_pending_calls (HCD-041). 12: memory_files (HCD-046).
// 14: reapuntes HCD pendientes, recuperables tras reiniciar el proceso.
// 15: sin cambio de catálogo; barre una vez las entregas de sesiones cerradas
// (HCD-081).
// 16: evidence for new command instincts, separate from historical totals (HCD-084).
const schemaVersion = 16

// esperaOcupadaMs es el busy_timeout de cada conexión.
const esperaOcupadaMs = 5000

type schemaExecer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

// migrate conserva el esquema solo aditivo en una transacción: evita las
// decenas de sincronizaciones medidas en Windows (R1). El atajo de versión
// evita pedir un bloqueo de escritura en bases al día. Cada cambio de catálogo
// exige subir schemaVersion. Excepción de migración al abrir: ADR 0001.
func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if version >= schemaVersion {
		return nil
	}
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("begin schema migration: %w", err)
	}
	defer tx.Rollback()
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read schema version in transaction: %w", err)
	}
	if version >= schemaVersion {
		return nil
	}
	// Una base sin memorias no es necesariamente nueva: pudo vaciarse antes de
	// actualizar. La distingue que la tabla existiera antes de crear el esquema.
	preexistia, err := tablaMemoriasExiste(tx)
	if err != nil {
		return err
	}
	if err := dropHCDV1(tx, version); err != nil {
		return err
	}
	if err := migrateSchema(tx); err != nil {
		return err
	}
	// Solo retira filas cuya memoria ya no existe: el esquema no cambia.
	if err := limpiarIndiceDeMemorias(tx); err != nil {
		return err
	}
	// PRAGMA no admite parámetros; el valor interpolado es una constante.
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
		return fmt.Errorf("set schema version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if preexistia {
		// Antes del VACUUM, para que recupere también lo que libera el barrido.
		if version < 15 {
			barridoUnicoDeEntregas(db)
		}
		limpiezaUnica(db)
	}
	return nil
}

// barridoUnicoDeEntregas retira, al subir a schema 15, las entregas de sesiones
// cerradas que acumularon las versiones anteriores (HCD-081). Va fuera de la
// transacción de la migración y es de mejor esfuerzo, como limpiezaUnica: un
// fallo no impide abrir la base y lo repara el siguiente mem optimize.
func barridoUnicoDeEntregas(db *sql.DB) {
	_, _ = barrerEntregasHuerfanas(context.Background(), db)
}

func tablaMemoriasExiste(tx *sql.Tx) (bool, error) {
	var existe bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'memories')`).Scan(&existe)
	if err != nil {
		return false, fmt.Errorf("comprobar base existente: %w", err)
	}
	return existe, nil
}

// limpiezaUnica retira de una base existente el texto que las versiones
// anteriores dejaron en páginas libres (HCD-013). Corre tras confirmar el esquema
// y se intenta una sola vez: un fallo no impide abrir la base ni hace esperar a
// cada apertura, y lo repara el siguiente purge, gc o compact (Q10).
func limpiezaUnica(db *sql.DB) {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	defer conEsperaCorta(ctx, conn)()
	if _, err := conn.ExecContext(ctx, `VACUUM`); err != nil {
		return
	}
	_ = vaciarWAL(ctx, conn)
}

// migrateSchema aplica el esquema de forma SOLO ADITIVA (specs/009-mitigacion-riesgos,
// Historia de Usuario 4): nuevas tablas vía CREATE TABLE/VIRTUAL TABLE IF NOT
// EXISTS, nuevas columnas vía addColumnIfMissing. NUNCA se hace DROP, ni
// RENAME, ni cambio de tipo sobre una columna/tabla ya existente — cualquier
// base de un proyecto de un mes en producción activa debe poder abrirse con
// cualquier versión posterior de gomemory sin migración manual. Si algún día
// hiciera falta un cambio incompatible, la mitigación proporcionada es
// versionar el bundle de export (ver domain.ExportVersion), no reescribir el
// esquema de mem.db en el lugar.
func migrateSchema(ex schemaExecer) error {
	if _, err := ex.Exec(`CREATE TABLE IF NOT EXISTS hcd_pending_retargets (
		project TEXT NOT NULL,
		unit_id TEXT NOT NULL,
		from_path TEXT NOT NULL,
		to_path TEXT NOT NULL,
		PRIMARY KEY (project, unit_id)
	)`); err != nil {
		return fmt.Errorf("migrate hcd pending retargets: %w", err)
	}
	if _, err := ex.Exec(hcdSchema); err != nil {
		return fmt.Errorf("migrate hcd: %w", err)
	}
	if err := addHCDNormColumns(ex); err != nil {
		return err
	}
	if _, err := ex.Exec(instinctSchema); err != nil {
		return fmt.Errorf("migrate instincts: %w", err)
	}
	if _, err := ex.Exec(socraticaSchema); err != nil {
		return fmt.Errorf("migrate socratica: %w", err)
	}
	if err := addSocraticaSpecifyColumns(ex); err != nil {
		return err
	}
	schema := fmt.Sprintf(`
	CREATE TABLE IF NOT EXISTS memories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		session_id TEXT,
		type TEXT NOT NULL DEFAULT 'learning',
		title TEXT NOT NULL DEFAULT '',
		content TEXT NOT NULL,
		filepath TEXT,
		created_at TEXT NOT NULL DEFAULT (%s),
		updated_at TEXT NOT NULL DEFAULT (%s)
	);
	CREATE TABLE IF NOT EXISTS sessions (
		id TEXT PRIMARY KEY,
		project TEXT NOT NULL,
		summary TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT (%s),
		ended_at TEXT
	);
	CREATE TABLE IF NOT EXISTS channel_activity (
		project TEXT NOT NULL,
		agent TEXT NOT NULL,
		scope TEXT NOT NULL,
		kind TEXT NOT NULL,
		fired_at TEXT,
		last_error TEXT NOT NULL DEFAULT '',
		last_error_at TEXT,
		PRIMARY KEY (project, agent, scope, kind)
	);
	-- Eventos de las protecciones de hooks (feature 035): un agregado por día,
	-- sin contenido. channel_activity guarda solo el último disparo y no cuenta.
	CREATE TABLE IF NOT EXISTS hook_guard_events (
		project TEXT NOT NULL,
		agent TEXT NOT NULL,
		kind TEXT NOT NULL,
		day TEXT NOT NULL,
		count INTEGER NOT NULL DEFAULT 0,
		last_detail TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL,
		PRIMARY KEY (project, agent, kind, day)
	);
	CREATE TABLE IF NOT EXISTS context_deliveries (
		session_id TEXT NOT NULL,
		kind TEXT NOT NULL,
		content_hash TEXT NOT NULL,
		delivered_at TEXT NOT NULL DEFAULT (%s),
		PRIMARY KEY (session_id, kind)
	);
	-- Evita los SCAN sessions de las consultas de turno y sesión (R10).
	CREATE INDEX IF NOT EXISTS idx_sessions_project_created ON sessions(project, created_at);
	CREATE INDEX IF NOT EXISTS idx_memories_project ON memories(project);
	CREATE INDEX IF NOT EXISTS idx_memories_type ON memories(type);
	CREATE INDEX IF NOT EXISTS idx_memories_created ON memories(created_at DESC);
	-- ListMemoriesBySession: filtra por (project, session_id) y el recorrido
	-- inverso del índice da created_at DESC, id DESC sin ordenar aparte.
	CREATE INDEX IF NOT EXISTS idx_memories_project_session ON memories(project, session_id, created_at);
	CREATE TABLE IF NOT EXISTS memory_relations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		memory_id_a INTEGER NOT NULL,
		memory_id_b INTEGER NOT NULL,
		relation TEXT NOT NULL,
		confidence REAL NOT NULL DEFAULT 1.0,
		reasoning TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT (%s),
		FOREIGN KEY (memory_id_a) REFERENCES memories(id),
		FOREIGN KEY (memory_id_b) REFERENCES memories(id)
	);
	CREATE INDEX IF NOT EXISTS idx_relations_project ON memory_relations(project);
	CREATE INDEX IF NOT EXISTS idx_relations_mem_a ON memory_relations(memory_id_a);
	CREATE INDEX IF NOT EXISTS idx_relations_mem_b ON memory_relations(memory_id_b);
	CREATE TABLE IF NOT EXISTS code_files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		path TEXT NOT NULL,
		hash TEXT NOT NULL,
		indexed_at TEXT NOT NULL DEFAULT (%s),
		UNIQUE(project, path)
	);
	CREATE INDEX IF NOT EXISTS idx_code_files_project ON code_files(project);
	CREATE TABLE IF NOT EXISTS code_nodes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		file_id INTEGER NOT NULL DEFAULT 0,
		kind TEXT NOT NULL,
		name TEXT NOT NULL,
		package TEXT NOT NULL DEFAULT '',
		file TEXT NOT NULL DEFAULT '',
		receiver TEXT NOT NULL DEFAULT '',
		signature TEXT NOT NULL DEFAULT '',
		start_line INTEGER NOT NULL DEFAULT 0,
		end_line INTEGER NOT NULL DEFAULT 0,
		exported INTEGER NOT NULL DEFAULT 0,
		UNIQUE(project, kind, name, file_id)
	);
	CREATE INDEX IF NOT EXISTS idx_code_nodes_project_name ON code_nodes(project, name);
	CREATE INDEX IF NOT EXISTS idx_code_nodes_file ON code_nodes(file_id);
	CREATE TABLE IF NOT EXISTS code_edges (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		from_id INTEGER NOT NULL,
		to_id INTEGER NOT NULL,
		kind TEXT NOT NULL,
		confidence REAL NOT NULL DEFAULT 1.0,
		src_file_id INTEGER NOT NULL DEFAULT 0,
		UNIQUE(project, from_id, to_id, kind)
	);
	CREATE INDEX IF NOT EXISTS idx_code_edges_from ON code_edges(from_id);
	CREATE INDEX IF NOT EXISTS idx_code_edges_to ON code_edges(to_id);
	CREATE INDEX IF NOT EXISTS idx_code_edges_src_file ON code_edges(src_file_id);
	CREATE TABLE IF NOT EXISTS code_pending_calls (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		src_file_id INTEGER NOT NULL,
		caller_id INTEGER NOT NULL,
		caller_pkg TEXT NOT NULL DEFAULT '',
		name TEXT NOT NULL,
		sel_alias TEXT NOT NULL DEFAULT '',
		import_path TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX IF NOT EXISTS idx_code_pending_calls_name ON code_pending_calls(project, name);
	CREATE INDEX IF NOT EXISTS idx_code_pending_calls_src_file ON code_pending_calls(src_file_id);
	CREATE TABLE IF NOT EXISTS adr_sync_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		memory_id INTEGER,
		provider TEXT NOT NULL,
		section TEXT NOT NULL,
		block_key TEXT NOT NULL,
		origin TEXT NOT NULL,
		status TEXT NOT NULL,
		content_hash TEXT NOT NULL DEFAULT '',
		last_synced_at TEXT NOT NULL DEFAULT (%s),
		created_at TEXT NOT NULL DEFAULT (%s),
		FOREIGN KEY (memory_id) REFERENCES memories(id)
	);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_adr_sync_memory ON adr_sync_records(project, memory_id) WHERE memory_id IS NOT NULL;
	CREATE UNIQUE INDEX IF NOT EXISTS idx_adr_sync_block ON adr_sync_records(project, provider, block_key);
	CREATE TABLE IF NOT EXISTS usage_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		session_id TEXT,
		operation TEXT NOT NULL,
		channel TEXT NOT NULL,
		baseline_tokens INTEGER NOT NULL DEFAULT 0,
		emitted_tokens INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL DEFAULT (%s)
	);
	CREATE INDEX IF NOT EXISTS idx_usage_project_session ON usage_records(project, session_id);
	CREATE INDEX IF NOT EXISTS idx_usage_created ON usage_records(created_at DESC);
	CREATE TABLE IF NOT EXISTS reviews (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		review_id TEXT NOT NULL,
		target_type TEXT NOT NULL,
		target_revision TEXT NOT NULL,
		target_digest TEXT NOT NULL,
		target_scope TEXT NOT NULL DEFAULT '[]',
		max_fix_rounds INTEGER NOT NULL DEFAULT 2,
		auto_fix_severities TEXT NOT NULL DEFAULT '["CRITICAL","HIGH"]',
		independence_level TEXT NOT NULL DEFAULT 'degraded',
		independence_reason TEXT NOT NULL DEFAULT '',
		round INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'frozen',
		verdict TEXT,
		created_at TEXT NOT NULL DEFAULT (%s),
		updated_at TEXT NOT NULL DEFAULT (%s),
		UNIQUE(project, review_id)
	);
	CREATE INDEX IF NOT EXISTS idx_reviews_project ON reviews(project);
	CREATE INDEX IF NOT EXISTS idx_reviews_status ON reviews(project, status);
	CREATE TABLE IF NOT EXISTS reviewer_results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		review_id INTEGER NOT NULL,
		reviewer TEXT NOT NULL,
		round INTEGER NOT NULL DEFAULT 0,
		provider TEXT NOT NULL DEFAULT '',
		model TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL,
		submitted_at TEXT NOT NULL DEFAULT (%s),
		FOREIGN KEY (review_id) REFERENCES reviews(id),
		UNIQUE(review_id, reviewer, round)
	);
	CREATE TABLE IF NOT EXISTS findings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		reviewer_result_id INTEGER NOT NULL,
		local_id TEXT NOT NULL,
		location TEXT NOT NULL DEFAULT '',
		severity TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT '',
		claim TEXT NOT NULL,
		evidence_class TEXT NOT NULL,
		evidence TEXT NOT NULL DEFAULT '[]',
		confidence TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (reviewer_result_id) REFERENCES reviewer_results(id),
		UNIQUE(reviewer_result_id, local_id)
	);
	CREATE TABLE IF NOT EXISTS consensus_findings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		review_id INTEGER NOT NULL,
		round INTEGER NOT NULL DEFAULT 0,
		consensus_local_id TEXT NOT NULL,
		status TEXT NOT NULL,
		severity TEXT NOT NULL DEFAULT '',
		claim TEXT NOT NULL DEFAULT '',
		source_finding_ids TEXT NOT NULL DEFAULT '[]',
		rejudgment_state TEXT,
		created_at TEXT NOT NULL DEFAULT (%s),
		FOREIGN KEY (review_id) REFERENCES reviews(id),
		UNIQUE(review_id, consensus_local_id)
	);
	CREATE INDEX IF NOT EXISTS idx_consensus_review ON consensus_findings(review_id);
	CREATE TABLE IF NOT EXISTS fix_rounds (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		review_id INTEGER NOT NULL,
		round INTEGER NOT NULL,
		base_target_digest TEXT NOT NULL,
		fixed_target_digest TEXT NOT NULL,
		addressed_consensus_ids TEXT NOT NULL DEFAULT '[]',
		modified_paths TEXT NOT NULL DEFAULT '[]',
		verification TEXT NOT NULL DEFAULT '[]',
		diff_digest TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT (%s),
		FOREIGN KEY (review_id) REFERENCES reviews(id),
		UNIQUE(review_id, round)
	);
	CREATE TABLE IF NOT EXISTS rejudgments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		review_id INTEGER NOT NULL,
		round INTEGER NOT NULL,
		consensus_finding_id INTEGER NOT NULL,
		reviewer TEXT NOT NULL,
		state TEXT NOT NULL,
		evidence TEXT NOT NULL DEFAULT '[]',
		created_at TEXT NOT NULL DEFAULT (%s),
		FOREIGN KEY (review_id) REFERENCES reviews(id),
		FOREIGN KEY (consensus_finding_id) REFERENCES consensus_findings(id),
		UNIQUE(review_id, round, consensus_finding_id, reviewer)
	);
	CREATE INDEX IF NOT EXISTS idx_rejudgments_finding ON rejudgments(consensus_finding_id);
	-- Octopus AAR (feature 027): una fila por DECISIÓN de enrutamiento. Las
	-- columnas del reporte del runtime nacen nulas y se completan cuando llega.
	--
	-- La forma de esta tabla ES la garantía de privacidad, no una promesa: NO
	-- tiene ninguna columna de texto libre alimentada por contenido. reason_code
	-- viene de un catálogo cerrado del dominio; route, status y quality son
	-- enums; el resto son identificadores y cifras. No existe un hueco por el
	-- que pueda colarse contexto, una transcripción o una credencial
	-- (INV-AAR-013, FR-047). Un test de contrato verifica el esquema.
	CREATE TABLE IF NOT EXISTS octopus_executions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project TEXT NOT NULL,
		plan_id TEXT NOT NULL DEFAULT '',
		task_id TEXT NOT NULL,
		task_class TEXT NOT NULL DEFAULT '',
		route TEXT NOT NULL,
		reason_code TEXT NOT NULL,
		parallel_group TEXT NOT NULL DEFAULT '',
		context_budget INTEGER NOT NULL DEFAULT 0,
		output_budget INTEGER NOT NULL DEFAULT 0,
		estimated_tokens INTEGER NOT NULL DEFAULT 0,
		decided_at TEXT NOT NULL DEFAULT (%s),
		status TEXT,
		context_tokens INTEGER,
		output_tokens INTEGER,
		duration_ms INTEGER,
		quality TEXT,
		reported_at TEXT
	);
	CREATE INDEX IF NOT EXISTS idx_octopus_project_class ON octopus_executions(project, task_class);
	CREATE INDEX IF NOT EXISTS idx_octopus_project_task ON octopus_executions(project, task_id);
	`, Now, Now, Now, Now, Now, Now, Now, Now, Now, Now, Now, Now, Now, Now, Now, Now)
	if _, err := ex.Exec(schema); err != nil {
		return err
	}

	// Motor nativo de compresión (feature 033, data-model.md). Las marcas de
	// tiempo NO usan Now: las escribe el repositorio con el ClockPort inyectado
	// (RFC 3339, UTC), para que TTL y ventana adaptativa sean deterministas en
	// pruebas. Ninguna tabla guarda contenido privado: los bloques privados no
	// generan originales (FR-024) y las estadísticas solo guardan cifras.
	if _, err := ex.Exec(`
	CREATE TABLE IF NOT EXISTS compression_originals (
		ref TEXT PRIMARY KEY,
		hash TEXT NOT NULL UNIQUE,
		project TEXT NOT NULL,
		content_gz BLOB NOT NULL,
		raw_bytes INTEGER NOT NULL,
		content_type TEXT NOT NULL,
		compressor TEXT NOT NULL,
		created_at TEXT NOT NULL,
		last_access_at TEXT NOT NULL,
		expires_at TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_compression_originals_expires ON compression_originals(expires_at);
	CREATE INDEX IF NOT EXISTS idx_compression_originals_access ON compression_originals(last_access_at);
	CREATE TABLE IF NOT EXISTS automatic_original_grants (
		project TEXT NOT NULL,
		agent TEXT NOT NULL,
		session_id TEXT NOT NULL,
		ref TEXT NOT NULL REFERENCES compression_originals(ref) ON DELETE CASCADE,
		PRIMARY KEY (project, agent, session_id, ref)
	);
	CREATE INDEX IF NOT EXISTS idx_automatic_original_grants_ref ON automatic_original_grants(ref);
	CREATE TRIGGER IF NOT EXISTS revoke_automatic_original_grants
	AFTER DELETE ON compression_originals
	BEGIN
		DELETE FROM automatic_original_grants WHERE ref = OLD.ref;
	END;
	CREATE TABLE IF NOT EXISTS delivered_blocks (
		session_id TEXT NOT NULL,
		block_hash TEXT NOT NULL,
		delivered_at TEXT NOT NULL,
		PRIMARY KEY (session_id, block_hash)
	);
	CREATE TABLE IF NOT EXISTS compression_stats (
		project TEXT NOT NULL,
		compressor TEXT NOT NULL,
		content_type TEXT NOT NULL,
		uses INTEGER NOT NULL DEFAULT 0,
		raw_tokens INTEGER NOT NULL DEFAULT 0,
		structural_tokens INTEGER NOT NULL DEFAULT 0,
		final_tokens INTEGER NOT NULL DEFAULT 0,
		omissions INTEGER NOT NULL DEFAULT 0,
		retrievals INTEGER NOT NULL DEFAULT 0,
		fallbacks INTEGER NOT NULL DEFAULT 0,
		latency_us_total INTEGER NOT NULL DEFAULT 0,
		updated_at TEXT NOT NULL,
		PRIMARY KEY (project, compressor, content_type)
	);
	CREATE TABLE IF NOT EXISTS compression_tuning (
		project TEXT NOT NULL,
		content_type TEXT NOT NULL,
		aggressiveness INTEGER NOT NULL,
		reason TEXT NOT NULL,
		-- Línea base del último ajuste: la tasa de recuperación se mide desde
		-- aquí, para no bajar la agresividad dos veces por las mismas
		-- recuperaciones.
		omissions_base INTEGER NOT NULL DEFAULT 0,
		retrievals_base INTEGER NOT NULL DEFAULT 0,
		updated_at TEXT NOT NULL,
		PRIMARY KEY (project, content_type)
	);
	`); err != nil {
		return err
	}

	// Columnas aditivas sobre tablas ya existentes. El esquema usa
	// `CREATE TABLE IF NOT EXISTS`, así que en bases previas estas columnas no se
	// crean solas: se agregan con ALTER idempotente (ignora "duplicate column").
	if err := addColumnIfMissing(ex, "memories", "origin_prompt", "TEXT"); err != nil {
		return err
	}
	if err := addColumnIfMissing(ex, "sessions", "last_prompt", "TEXT"); err != nil {
		return err
	}
	// HCD-036 (schema 10): cada conversación de agente tiene su sesión. Nullable:
	// una sesión anterior no tiene conversación y se lee como antes.
	if err := addColumnIfMissing(ex, "sessions", "conversation_id", "TEXT"); err != nil {
		return err
	}
	// Feature 035: las salidas sin ganancia se cuentan aparte; no son una
	// degradación y antes inflaban esa columna en mem pack savings.
	if err := addColumnIfMissing(ex, "compression_stats", "no_gains", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}

	// Feature 028: el ledger de revisión gana el target vigente, la autorización de
	// corrección, la identidad esperada de cada revisor y la huella de la ronda de
	// consenso. Todas nullable a propósito: una base anterior a 028 sigue abriendo,
	// su target vigente se interpreta como el original y su corrección como
	// autorizada, que es su comportamiento histórico.
	if err := addColumnIfMissing(ex, "reviews", "current_target_digest", "TEXT"); err != nil {
		return err
	}
	if err := addColumnIfMissing(ex, "reviews", "fix_authorized", "INTEGER"); err != nil {
		return err
	}
	if err := addColumnIfMissing(ex, "reviews", "reviewer_a_provider", "TEXT"); err != nil {
		return err
	}
	if err := addColumnIfMissing(ex, "reviews", "reviewer_a_model", "TEXT"); err != nil {
		return err
	}
	if err := addColumnIfMissing(ex, "reviews", "reviewer_b_provider", "TEXT"); err != nil {
		return err
	}
	if err := addColumnIfMissing(ex, "reviews", "reviewer_b_model", "TEXT"); err != nil {
		return err
	}
	if err := addColumnIfMissing(ex, "consensus_findings", "round_fingerprint", "TEXT"); err != nil {
		return err
	}

	// rejudgment_round fecha el estado agregado de re-juicio. Nullable a propósito:
	// una base anterior la interpreta como ronda 0, que nunca es la ronda vigente de
	// una re-revisión, así que sus hallazgos confirmados vuelven a exigir re-juicio
	// en vez de aprobarse con el veredicto de una corrección pasada.
	if err := addColumnIfMissing(ex, "consensus_findings", "rejudgment_round", "INTEGER"); err != nil {
		return err
	}

	// Revisión acumulativa (HCD-032, schema 9): enlace con la revisión anterior,
	// delta y herencia. Aditivo: una revisión anterior se lee sin enlace.
	for _, col := range [][3]string{
		{"reviews", "since_review_id", "TEXT"},
		{"reviews", "delta_scope", "TEXT"},
		{"reviews", "delta_source", "TEXT"},
		{"findings", "settled_ref", "INTEGER"},
		{"findings", "settled", "INTEGER"},
	} {
		if err := addColumnIfMissing(ex, col[0], col[1], col[2]); err != nil {
			return err
		}
	}
	if _, err := ex.Exec(`CREATE TABLE IF NOT EXISTS review_inherited (
		review_id INTEGER NOT NULL,
		consensus_id INTEGER NOT NULL,
		from_review_id TEXT NOT NULL,
		status TEXT NOT NULL,
		severity TEXT NOT NULL,
		claim TEXT NOT NULL,
		files TEXT NOT NULL DEFAULT '[]',
		PRIMARY KEY (review_id, consensus_id)
	)`); err != nil {
		return fmt.Errorf("migrate review_inherited: %w", err)
	}

	// topic_key (feature 008): agrupa memorias por tópico para el upsert de dedup.
	// El índice va DESPUÉS del ALTER (referencia la columna recién creada) y es
	// parcial: solo indexa filas con tópico. Idempotente (IF NOT EXISTS).
	if err := addColumnIfMissing(ex, "memories", "topic_key", "TEXT"); err != nil {
		return err
	}
	if err := addColumnIfMissing(ex, "memories", "source_review_id", "INTEGER"); err != nil {
		return err
	}
	_, _ = ex.Exec(`CREATE INDEX IF NOT EXISTS idx_memories_topic ON memories(project, topic_key) WHERE topic_key IS NOT NULL`)

	// Enlace memoria → archivos citados (HCD-046): una ficha del historial cita
	// varios archivos y filepath solo guarda uno. El contexto de edición busca
	// por ruta, de ahí el índice por (project, path).
	if _, err := ex.Exec(`CREATE TABLE IF NOT EXISTS memory_files (
		project TEXT NOT NULL,
		memory_id INTEGER NOT NULL,
		path TEXT NOT NULL,
		PRIMARY KEY (memory_id, path)
	)`); err != nil {
		return fmt.Errorf("create memory_files: %w", err)
	}
	if _, err := ex.Exec(`CREATE INDEX IF NOT EXISTS idx_memory_files_path ON memory_files(project, path)`); err != nil {
		return fmt.Errorf("create idx_memory_files_path: %w", err)
	}

	// Unique index sobre el par de una relación. Best-effort: si la base ya
	// tiene pares duplicados, CREATE UNIQUE INDEX FALLA y no queda índice (la
	// migración es solo aditiva y no borra filas). Por eso formSynapse no
	// depende de él: comprueba el par con NOT EXISTS en la misma sentencia.
	_, _ = ex.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_relations_pair ON memory_relations(project, memory_id_a, memory_id_b)`)

	// FTS5 es best-effort y separado del schema principal: si la build de
	// sqlite en uso no lo soporta, code_search simplemente no existe y
	// SearchNodes cae a LIKE — no debe romper la migración del resto de
	// gomemory (memorias, sesiones, relaciones).
	_, _ = ex.Exec(`CREATE VIRTUAL TABLE IF NOT EXISTS code_search USING fts5(
		name, signature, package, node_id UNINDEXED
	)`)

	// FTS5 para memorias (specs/009-mitigacion-riesgos, Historia de Usuario 3):
	// mismo trato best-effort que code_search — si el build no soporta FTS5,
	// memory_search simplemente no existe y SearchMemories cae a LIKE.
	_, _ = ex.Exec(`CREATE VIRTUAL TABLE IF NOT EXISTS memory_search USING fts5(
		title, content, memory_id UNINDEXED
	)`)

	return nil
}

// addColumnIfMissing agrega una columna a una tabla si aún no existe. Es
// idempotente: SQLite no soporta `ADD COLUMN IF NOT EXISTS`, así que solo se
// ignora el error de columna duplicada (base ya migrada). Cualquier otro fallo
// aborta la migración: marcar user_version sin la columna dejaría lecturas rotas
// y sin reintento.
func addColumnIfMissing(ex schemaExecer, table, column, typ string) error {
	if _, err := ex.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, typ)); err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		return fmt.Errorf("add column %s.%s: %w", table, column, err)
	}
	return nil
}
