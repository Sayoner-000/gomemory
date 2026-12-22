# Ofrecer ACR y ADM al terminar hcd-fusion

ID: HCD-133
Tipo: evolution
Carril: fast
Motivo: Cambio de una skill con la opción ya elegida por la persona, sin decisiones abiertas

## Intención
Que /hcd-fusion ofrezca, con confirmación y No por defecto, una revisión externa ADM o ACR cuando la fusión se ejecutó, sin gastar tokens si la persona no la pide


## Alcance
Incluido: en la plantilla de la skill `hcd-fusion`, un paso que ofrece una revisión externa (ADM, ACR o ambas) con «No» por defecto y solo si la fusión se ejecutó; la línea informativa `Revisión externa:` en el informe; hallazgos confirmados como tarea nueva o rechazo justificado; prueba de contrato, `docs/MANUAL.md` y CHANGELOG.
Excluido: cambios en el motor `mem hcd` y puerta de cierre para la revisión externa; cambios en las skills ACR y ADM; cambios en pi-gomemory (hereda la skill); commit, push, PR y publicación.
Hogar canónico: `infrastructure/templates/hcd/hcd-fusion/SKILL.md`; reutiliza las skills `adversarial-consensus-review` y `defensive-qa-audit` que ya instala gomemory.

Decisiones previas: HCD-120 no descartó una revisión externa y exige que la skill sea agnóstica del agente (C-08); HCD-131 fijó que el motor solo valida `work_revision` y `Resultado:`, así que la línea nueva no lo afecta.

## ¿Qué pasa si no lo hacemos?
La fusión la hace el mismo agente que escribió el código. La revisión independiente depende de que la persona recuerde pedir ACR o ADM a mano.

## Alternativa más barata
No cambiar nada y seguir pidiéndolas a mano: cuesta cero, pero se olvida. Se elige la siguiente más barata, un paso de texto en la skill, frente a registrar la revisión en el motor, que cuesta más y penalizaría a quien no tiene tokens u otros agentes.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. Ofrecer la revisión externa con confirmación en la skill hcd-fusion → go test ./tests/contract -run 'TestHCD133|TestHCDFusion' -count=1
- [x] 2. Documentar la oferta en docs/MANUAL.md y CHANGELOG.md → grep -q 'HCD-133' docs/MANUAL.md && grep -q 'HCD-133' CHANGELOG.md
- [x] 3. Regresión de plantillas, instalación y motor (regresión final: sin rojo) → go vet ./... && go test ./... -count=1
- [x] 4. Explicar ACR, ADM y la independencia en una nota dentro de la propia pregunta → go test ./tests/contract -run 'TestHCD133ExternalReview/nota' -count=1

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-22 07:04 -05:00 · tarea 1 · rojo observado · caducada · `go test ./tests/contract -run 'TestHCD133|TestHCDFusion' -count=1` (salida 1)
      --- FAIL: TestHCD133ExternalReview (0.00s)
          --- FAIL: TestHCD133ExternalReview/oferta (0.00s)
              hcd133_external_review_test.go:16: falta la sección "## 4. Revisión externa"
          --- FAIL: TestHCD133ExternalReview/informe (0.00s)
              hcd133_external_review_test.go:25: falta la sección "## 5. Informe"
      FAIL
      FAIL	mem/tests/contract	0.442s
      FAIL
- 2026-12-22 07:04 -05:00 · tarea 2 · rojo observado · caducada · `grep -q 'HCD-133' docs/MANUAL.md && grep -q 'HCD-133' CHANGELOG.md` (salida 1)
- 2026-12-22 07:05 -05:00 · tarea 2 · verde · caducada · `grep -q 'HCD-133' docs/MANUAL.md && grep -q 'HCD-133' CHANGELOG.md` (salida 0)
- 2026-12-22 07:05 -05:00 · tarea 1 · falló · caducada · `go test ./tests/contract -run 'TestHCD133|TestHCDFusion' -count=1` (salida 1)
      --- FAIL: TestHCD133ExternalReview (0.00s)
          --- FAIL: TestHCD133ExternalReview/informe (0.00s)
              hcd133_external_review_test.go:26: falta "Revisión externa: <"
      FAIL
      FAIL	mem/tests/contract	0.287s
      FAIL
- 2026-12-22 07:05 -05:00 · tarea 3 · verde · caducada · `go vet ./... && go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.339s
      ok  	mem/adapters/secondary/hostbind	0.343s
      ok  	mem/adapters/secondary/i18n	0.102s
      ok  	mem/adapters/secondary/launcher	0.583s
      ok  	mem/adapters/secondary/persistence	29.906s
      ok  	mem/adapters/secondary/release	0.530s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.153s
      ok  	mem/adapters/secondary/speckit	0.113s
      ok  	mem/adapters/secondary/tokens	0.099s
      ok  	mem/adapters/secondary/usage	0.096s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	58.968s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.333s
      ok  	mem/domain/i18n	0.168s
      ok  	mem/infrastructure	1.921s
      ok  	mem/tests/contract	105.325s
      ok  	mem/tests/integration	54.056s
      ?   	mem/version	[no test files]
- 2026-12-22 07:05 -05:00 · tarea 1 · verde · caducada · `go test ./tests/contract -run 'TestHCD133|TestHCDFusion' -count=1` (salida 0)
      ok  	mem/tests/contract	0.248s
- 2026-12-22 07:07 -05:00 · tarea 2 · verde · caducada · `grep -q 'HCD-133' docs/MANUAL.md && grep -q 'HCD-133' CHANGELOG.md` (salida 0)
- 2026-12-22 07:14 -05:00 · tarea 4 · rojo observado · caducada · `go test ./tests/contract -run 'TestHCD133ExternalReview/nota' -count=1` (salida 1)
      --- FAIL: TestHCD133ExternalReview (0.00s)
          --- FAIL: TestHCD133ExternalReview/nota (0.00s)
              hcd133_external_review_test.go:32: falta "Nota"
              hcd133_external_review_test.go:32: falta "Auditoría Defensiva Multilenguaje"
              hcd133_external_review_test.go:32: falta "Revisión Adversarial por Consenso"
              hcd133_external_review_test.go:32: falta "fugas"
              hcd133_external_review_test.go:32: falta "sin ver las conclusiones del otro"
              hcd133_external_review_test.go:32: falta "uno después de otro"
              hcd133_external_review_test.go:32: falta "independencia degradada"
              hcd133_external_review_test.go:32: falta "No corrigen código"
      FAIL
      FAIL	mem/tests/contract	0.371s
      FAIL
- 2026-12-22 07:14 -05:00 · tarea 4 · verde · vigente · `go test ./tests/contract -run 'TestHCD133ExternalReview/nota' -count=1` (salida 0)
      ok  	mem/tests/contract	0.260s
- 2026-12-22 07:14 -05:00 · tarea 1 · verde · vigente · `go test ./tests/contract -run 'TestHCD133|TestHCDFusion' -count=1` (salida 0)
      ok  	mem/tests/contract	0.240s
- 2026-12-22 07:14 -05:00 · tarea 2 · verde · vigente · `grep -q 'HCD-133' docs/MANUAL.md && grep -q 'HCD-133' CHANGELOG.md` (salida 0)
- 2026-12-22 07:14 -05:00 · tarea 3 · verde · vigente · `go vet ./... && go test ./... -count=1` (salida 0)
      ok  	mem/adapters/secondary/hcdfiles	8.207s
      ok  	mem/adapters/secondary/hostbind	0.259s
      ok  	mem/adapters/secondary/i18n	0.211s
      ok  	mem/adapters/secondary/launcher	0.564s
      ok  	mem/adapters/secondary/persistence	30.240s
      ok  	mem/adapters/secondary/release	0.562s
      ?   	mem/adapters/secondary/requestcompression	[no test files]
      ok  	mem/adapters/secondary/rulesfs	0.159s
      ok  	mem/adapters/secondary/speckit	0.220s
      ok  	mem/adapters/secondary/tokens	0.218s
      ok  	mem/adapters/secondary/usage	0.121s
      ?   	mem/application/ports	[no test files]
      ok  	mem/application/usecases	55.784s
      ?   	mem/assets	[no test files]
      ok  	mem/domain	0.242s
      ok  	mem/domain/i18n	0.120s
      ok  	mem/infrastructure	1.925s
      ok  	mem/tests/contract	102.064s
      ok  	mem/tests/integration	51.739s
      ?   	mem/version	[no test files]

## Siguiente
Cerrada con aprobación sobre la revisión 94adfa2ef092.

## Fusión
work_revision: 94adfa2ef092
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: omitida: Vía rápida sin señales; cero líneas de código de producción, ningún archivo de producción supera 1000 líneas y `mem hcd impact --cycles` da 0 ciclos con cobertura completa.
