# Simplificar HCD y gitlab-release sin debilitar controles

ID: HCD-110
Tipo: evolution
Carril: fast
Motivo: Plan aprobado, sin cambios de política de invalidación en producción

## Intención
Simplificar HCD y gitlab-release sin debilitar controles


## Alcance
Incluido: skills HCD y gitlab-release, contratos Go y mediciones. Extiende HCD-103/107/108 conservando CI temprano, Git separado y análisis de impacto. Constitución §§3,10 y Playbook HCD-CLEAN-02, HCD-SOLID-SRP: probar instrucciones y aislar el experimento del motor.
Excluido: cambiar huellas en producción, protecciones, workflows, publicar o instalar.

## ¿Qué pasa si no lo hacemos?
Se repiten consultas y reglas, y puede cerrarse una revisión antes de preparar sus metadatos.

## Alternativa más barata
Documentar atajos sin contratos no protege de regresiones en las copias distribuidas.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Contabilizar llamadas HCD por escenario → línea base
- [x] 2. Contabilizar consultas GitHub por entrega → línea base
- [x] 3. Medir contexto repetido entre skills → coste inicial
- [x] 4. Reutilizar respuestas vigentes → menos consultas show
- [x] 5. Consolidar reglas comunes → instrucciones sin duplicación
- [x] 6. Unificar análisis de cierre → una presentación vigente
- [x] 7. Agrupar etapas de vía rápida → tres bloques operativos
- [x] 8. Clasificar consultas CI por necesidad → matriz de consultas
- [x] 9. Reutilizar evidencia local equivalente → menos ejecuciones
- [x] 10. Ordenar preparación y cierre → alcance inequívoco
- [x] 11. Reducir informes rutinarios → resumen por excepciones
- [x] 12. Clasificar las 28 caducidades → causas documentadas
- [x] 13. Probar invalidación selectiva → comparativa de seguridad
- [x] 14. Ejecutar contratos HCD y verificar distribución de skills → garantías preservadas y copias equivalentes
- [x] 15. Simular integración y publicación → controles preservados
- [x] 16. Comparar métricas iniciales y finales → ahorro demostrado

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-15 21:38 -05:00 · tarea 4,5,6,7,8,9,10,11,15 · rojo observado · caducada · `go test ./tests/contract -run ^TestHCD110\(Skills\|Release\)$ -v` (salida 1)
          --- FAIL: TestHCD110Skills/hcd-slice (0.00s)
          --- FAIL: TestHCD110Skills/hcd-tasks (0.00s)
          --- FAIL: TestHCD110Skills/hcd-verify (0.00s)
      === RUN   TestHCD110Release
          hcd110_protocol_test.go:55: falta "Solo si la base"
          hcd110_protocol_test.go:55: falta "mismo contenido"
          hcd110_protocol_test.go:55: falta "mismo entorno"
          hcd110_protocol_test.go:55: falta "no sustituye el CI"
          hcd110_protocol_test.go:55: falta "Resumen por excepciones"
          hcd110_protocol_test.go:55: falta "cierre vigente"
      === RUN   TestHCD110Release/integrar
          hcd110_protocol_test.go:67: paso ausente o desordenado: Cierre antes del commit
      === RUN   TestHCD110Release/publicar
          hcd110_protocol_test.go:67: paso ausente o desordenado: Cierre antes del commit
      --- FAIL: TestHCD110Release (0.00s)
          --- FAIL: TestHCD110Release/integrar (0.00s)
          --- FAIL: TestHCD110Release/publicar (0.00s)
      FAIL
      FAIL	mem/tests/contract	0.433s
      FAIL
- 2026-12-15 21:39 -05:00 · tarea 4,5,6,7,8,9,10,11,15 · verde · caducada · `go test ./tests/contract -run ^TestHCD110\(Skills\|Release\)$ -v` (salida 0)
          hcd110_protocol_test.go:42: 28017 caracteres, 1 bloques comunes
      --- PASS: TestHCD110Skills (0.00s)
          --- PASS: TestHCD110Skills/hcd (0.00s)
          --- PASS: TestHCD110Skills/hcd-analyze (0.00s)
          --- PASS: TestHCD110Skills/hcd-approve (0.00s)
          --- PASS: TestHCD110Skills/hcd-clarify (0.00s)
          --- PASS: TestHCD110Skills/hcd-close (0.00s)
          --- PASS: TestHCD110Skills/hcd-define (0.00s)
          --- PASS: TestHCD110Skills/hcd-implement (0.00s)
          --- PASS: TestHCD110Skills/hcd-slice (0.00s)
          --- PASS: TestHCD110Skills/hcd-tasks (0.00s)
          --- PASS: TestHCD110Skills/hcd-verify (0.00s)
      === RUN   TestHCD110Release
      === RUN   TestHCD110Release/integrar
      === RUN   TestHCD110Release/publicar
      --- PASS: TestHCD110Release (0.00s)
          --- PASS: TestHCD110Release/integrar (0.00s)
          --- PASS: TestHCD110Release/publicar (0.00s)
      PASS
      ok  	mem/tests/contract	0.510s
- 2026-12-15 21:40 -05:00 · tarea 12,13 · verde · caducada · `go test ./tests/contract -run ^TestHCD110\(Evidence\|Selective\)$ -v` (salida 0)
          hcd110_protocol_test.go:108: vigentes=32 caducadas con mismo comando=27 con cambio=1
      --- PASS: TestHCD110Evidence (0.00s)
      === RUN   TestHCD110Selective
      === RUN   TestHCD110Selective/directo
      === RUN   TestHCD110Selective/transitivo
      === RUN   TestHCD110Selective/cambio_global
      === RUN   TestHCD110Selective/cobertura_parcial
      === RUN   TestHCD110Selective/otro_entorno
      === RUN   TestHCD110Selective/desconocido
      === RUN   TestHCD110Selective/independiente
      --- PASS: TestHCD110Selective (0.00s)
          --- PASS: TestHCD110Selective/directo (0.00s)
          --- PASS: TestHCD110Selective/transitivo (0.00s)
          --- PASS: TestHCD110Selective/cambio_global (0.00s)
          --- PASS: TestHCD110Selective/cobertura_parcial (0.00s)
          --- PASS: TestHCD110Selective/otro_entorno (0.00s)
          --- PASS: TestHCD110Selective/desconocido (0.00s)
          --- PASS: TestHCD110Selective/independiente (0.00s)
      PASS
      ok  	mem/tests/contract	0.298s
- 2026-12-15 21:40 -05:00 · tarea 14 · falló · caducada · `go test ./tests/contract ./adapters/primary/setup ./adapters/primary/cli/hcd ./domain ./application/usecases -run "Test(HCD|GitlabRelease|SkillSources)"` (salida 1)
      ule "4. **Preguntar antes que suponer.** Ante una ambigüedad que cambie comportamiento, contrato, datos, seguridad o alcance, abre una aclaración con `mem hcd clarify --ask` y pregunta con 2 a 4 opciones y una recomendación justificada. No elijas la interpretación más probable."
          hcd_skills_test.go:67: ../../../infrastructure/templates/hcd/hcd-verify/SKILL.md lacks common rule "5. **Aprobación citada.** Para aprobar o cerrar, muestra la revisión de 12 hexadecimales, pide una elección explícita y pasa la respuesta literal de la persona en `--quote`. Nunca redactes tú la cita."
          hcd_skills_test.go:67: ../../../infrastructure/templates/hcd/hcd-verify/SKILL.md lacks common rule "6. **La casilla no es la prueba.** Una tarea solo está hecha cuando `mem hcd verify` registró su comprobación vigente. Si cambias código después, la evidencia caduca y hay que volver a verificar."
          hcd_skills_test.go:67: ../../../infrastructure/templates/hcd/hcd-verify/SKILL.md lacks common rule "7. **Siguiente paso único.** Termina cada respuesta con el `next_action` del motor: la skill siguiente y por qué. Los `warnings` son informativos y no sustituyen ni compiten con `next_action`."
          hcd_skills_test.go:67: ../../../infrastructure/templates/hcd/hcd-verify/SKILL.md lacks common rule "8. **Privacidad.** No pongas secretos en el documento, las evidencias ni las citas."
          hcd_skills_test.go:67: ../../../infrastructure/templates/hcd/hcd-verify/SKILL.md lacks common rule "9. **Normas sin relecturas.** Lee `mem constitution` y `mem playbook` **una sola vez al definir** la unidad y cita las secciones aplicables. En los pasos restantes cita únicamente sus huellas (`constitution_revision` y `playbook_revision`), salvo que `norms_changed` sea `true` (en ese caso, relee lo que cambió y vuelve a aprobar con `/hcd-approve`)."
      FAIL
      FAIL	mem/adapters/primary/setup	1.388s
      ok  	mem/adapters/primary/cli/hcd	8.111s
      ok  	mem/domain	0.173s
      ok  	mem/application/usecases	81.839s
      FAIL
- 2026-12-15 21:42 -05:00 · tarea 14 · verde · vigente · `go test ./tests/contract ./adapters/primary/setup ./adapters/primary/cli/hcd ./domain ./application/usecases -run "Test(HCD|GitlabRelease|SkillSources)"` (salida 0)
      ok  	mem/tests/contract	10.072s
      ok  	mem/adapters/primary/setup	1.362s
      ok  	mem/adapters/primary/cli/hcd	(cached)
      ok  	mem/domain	(cached)
      ok  	mem/application/usecases	(cached)
- 2026-12-15 21:42 -05:00 · tarea 1,2,3 · manual · vigente
      Base 18745b9, recuento de instrucciones, no tráfico. HCD: seis entradas define/tasks/implement/verify/analyze/close con respuesta vigente, seis show de entrada, sin contar refrescos tras edición. GitHub antes del push, una página y una base: workflows, permisos, reglas, protección, check-runs y status de base = 6 familias; con PR existente +2. Diez SKILL.md HCD: 42407 caracteres, bloque común de 1997 caracteres repetido en nueve pasos además de la entrada.
- 2026-12-15 21:43 -05:00 · tarea 16 · manual · vigente
      Comparación estática con tareas 1–3. Con respuesta vigente, 6 consultas de entrada pasan a 0; sin vigencia se consulta. Nueve bloques secundarios de 1997 a 293 caracteres cada uno (-85,3%); corpus HCD de 42407 a 28017 (-33,9%). Sin condición de base, GitHub previo al push pasa de 6 a 4 familias sin PR (-33,3%) y de 8 a 6 con PR (-25%); si se exige base no hay ahorro. No son latencias ni llamadas reales. Simulación sobre eventos de v2.73.0/1: sin autorización o con SHA de PR no se publica, con SHA de main se pasa a verificar artefactos y con PR fallido se bloquea.
- 2026-12-15 21:43 -05:00 · tarea 4,5,6,7,8,9,10,11,15 · verde · vigente · `go test ./tests/contract -run ^TestHCD110\(Skills\|Release\)$ -v` (salida 0)
          hcd110_protocol_test.go:42: 28017 caracteres, 1 bloques comunes
      --- PASS: TestHCD110Skills (0.00s)
          --- PASS: TestHCD110Skills/hcd (0.00s)
          --- PASS: TestHCD110Skills/hcd-analyze (0.00s)
          --- PASS: TestHCD110Skills/hcd-approve (0.00s)
          --- PASS: TestHCD110Skills/hcd-clarify (0.00s)
          --- PASS: TestHCD110Skills/hcd-close (0.00s)
          --- PASS: TestHCD110Skills/hcd-define (0.00s)
          --- PASS: TestHCD110Skills/hcd-implement (0.00s)
          --- PASS: TestHCD110Skills/hcd-slice (0.00s)
          --- PASS: TestHCD110Skills/hcd-tasks (0.00s)
          --- PASS: TestHCD110Skills/hcd-verify (0.00s)
      === RUN   TestHCD110Release
      === RUN   TestHCD110Release/integrar
      === RUN   TestHCD110Release/publicar
      --- PASS: TestHCD110Release (0.00s)
          --- PASS: TestHCD110Release/integrar (0.00s)
          --- PASS: TestHCD110Release/publicar (0.00s)
      PASS
      ok  	mem/tests/contract	(cached)
- 2026-12-15 21:43 -05:00 · tarea 12,13 · verde · vigente · `go test ./tests/contract -run ^TestHCD110\(Evidence\|Selective\)$ -v` (salida 0)
          hcd110_protocol_test.go:108: vigentes=32 caducadas con mismo comando=27 con cambio=1
      --- PASS: TestHCD110Evidence (0.00s)
      === RUN   TestHCD110Selective
      === RUN   TestHCD110Selective/directo
      === RUN   TestHCD110Selective/transitivo
      === RUN   TestHCD110Selective/cambio_global
      === RUN   TestHCD110Selective/cobertura_parcial
      === RUN   TestHCD110Selective/otro_entorno
      === RUN   TestHCD110Selective/desconocido
      === RUN   TestHCD110Selective/independiente
      --- PASS: TestHCD110Selective (0.00s)
          --- PASS: TestHCD110Selective/directo (0.00s)
          --- PASS: TestHCD110Selective/transitivo (0.00s)
          --- PASS: TestHCD110Selective/cambio_global (0.00s)
          --- PASS: TestHCD110Selective/cobertura_parcial (0.00s)
          --- PASS: TestHCD110Selective/otro_entorno (0.00s)
          --- PASS: TestHCD110Selective/desconocido (0.00s)
          --- PASS: TestHCD110Selective/independiente (0.00s)
      PASS
      ok  	mem/tests/contract	0.310s

## Siguiente
Cerrada con aprobación sobre la revisión ac1e941e2d70.
