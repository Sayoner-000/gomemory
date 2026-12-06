package cli

import (
	"context"
	"flag"
	"os"
	"strings"

	"mem/application/usecases"
)

// planMethod es el método de descomposición atómica embebido en el binario
// (feature 013). Lo inyecta el composition root vía SetPlanMethod, igual que
// TemplatesFS: la capa de aplicación no debe leer del sistema de archivos, y
// mantener una sola copia en el binario evita que método y envoltorios
// distribuidos diverjan. Vacío (p. ej. en algunos tests) degrada con gracia:
// se emite solo el contexto.
var planMethod string

// SetPlanMethod inyecta el método embebido. Lo llama el composition root al
// arrancar.
func SetPlanMethod(method string) { planMethod = method }

// PlanMethod devuelve el método inyectado. Lo usan las rutas que necesitan
// distribuirlo (envoltorios nativos por agente) para no reabrir la plantilla.
func PlanMethod() string { return planMethod }

// CmdPlanContext implementa `mem plan-context`: entrega el método de
// descomposición atómica junto con el contexto histórico del proyecto, en una
// sola llamada, para que el agente lo invoque al entrar en modo plan.
//
// Es la vía de línea de comandos del mismo contrato que expone la tool MCP
// get_plan_context — ambas devuelven el mismo documento; solo cambia el
// transporte. Existe para los agentes que no tienen el servidor MCP conectado.
//
// El código de salida es SIEMPRE 0: ninguna condición puede interrumpir el modo
// plan del agente (feature 013, FR-034).
func CmdPlanContext(deps *Deps, args []string) {
	fs := newFlagSet("plan-context", flag.ContinueOnError)
	// --full recupera el historial completo aunque ya se haya entregado en esta
	// sesión (feature 023, FR-010). Existe para el caso en que la sesión perdió
	// el material —una compactación, por ejemplo— y el registro sigue creyendo
	// que el agente lo tiene: sin esta salida, la supresión lo dejaría sin
	// contexto y creyendo que lo tiene.
	full := fs.Bool("full", false, "Entrega el historial completo aunque ya se haya entregado en esta sesión")
	if err := fs.Parse(args); err != nil {
		return
	}

	out, err := buildPlanContextDocFull(deps, *full)
	if err != nil {
		// Inalcanzable con la implementación actual (Build no propaga errores
		// ambientales), pero si alguna vez lo hiciera, salir en silencio sigue
		// siendo preferible a romper el modo plan.
		return
	}
	if out == "" {
		return
	}
	_, _ = os.Stdout.WriteString(out + "\n")
}

// buildPlanContextDocFull arma el documento aplicando el gate de configuración.
// Con full=true se ignora el registro de entregas y se devuelve todo.
func buildPlanContextDocFull(deps *Deps, full bool) (string, error) {
	// Las fichas del historial entran en el contexto de plan: se ponen al día
	// antes, con mejor esfuerzo (HCD-082).
	if deps != nil {
		deps.HistoryQuery.Refresh(context.Background())
	}
	var disabled bool
	var lang string
	if deps != nil && deps.SettingsRepo != nil {
		s := deps.SettingsRepo.Read(deps.Root)
		disabled = s.AtomicPlanDisabled
		lang = s.Language
	}
	method := planMethod
	if lang != "" {
		if tmpl, err := getCatalog().GetTemplate(lang, "atomic_plan"); err == nil && tmpl != "" {
			method = tmpl
		}
	}
	log := deps.DeliveryLog
	if full {
		log = nil // sin registro, el caso de uso entrega el documento completo
	}
	doc, err := usecases.NewPlanContext(method, contextBuilderForLang(deps, lang), log).Build(disabled)
	if err != nil || full {
		return doc, err
	}
	// Nivel max (feature 033): SOLO el delta de sesión. No se pasa por el motor
	// de compresión porque el documento lleva el método de planificación, que
	// son instrucciones y no admite recortes. El delta no toca el método (no es
	// una sección de memorias) y la supresión por hash del caso de uso sigue
	// siendo la primera defensa.
	return applyPlanDelta(deps, doc), nil
}

func isContextDocumentHeader(doc string) bool {
	trimmed := strings.TrimSpace(doc)
	if strings.HasPrefix(trimmed, "# Memoria del Proyecto") {
		return true
	}
	cat := getCatalog()
	for _, code := range cat.SupportedCodes() {
		if title := strings.TrimSpace(cat.Get(code, "context_title")); title != "" && title != "context_title" && strings.HasPrefix(trimmed, title) {
			return true
		}
	}
	return false
}

// applyPlanDelta separa el método del historial (PlanContext los une con
// planSeparator) y aplica a cada parte su delta: el método como bloque
// entero, el historial por entradas.
func applyPlanDelta(deps *Deps, doc string) string {
	if !deltaActivo(deps) {
		return doc
	}
	method, history, found := strings.Cut(doc, planSeparator)
	if !found {
		// Solo método o solo historial.
		if isContextDocumentHeader(doc) {
			return applyContextDelta(deps, doc)
		}
		method, history = doc, ""
	}
	ctx, cancel := deltaCtx()
	defer cancel()
	method = usecases.SessionDelta{Blocks: deps.DeliveredBlocks}.ApplyWhole(ctx, method, usecases.MethodAlreadyDelivered)
	if !found {
		return method
	}
	return method + planSeparator + applyContextDelta(deps, history)
}

// planSeparator es el mismo que usa usecases.PlanContext para unir método e
// historial.
const planSeparator = "\n\n---\n\n"
