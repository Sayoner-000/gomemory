# La puerta de fusión acepta omisiones mal escritas y da un mensaje vacío sin work_revision

ID: HCD-132
Tipo: fix
Carril: fast
Motivo: corrección con reproducción clara en dos funciones de dominio, sin decisiones abiertas

## Intención
Que «## Fusión» con «omitida» seguida de cualquier separador cuente como omisión (y en carril completo se rechace, en vía rápida exija motivo), y que falte work_revision produzca un mensaje legible (ACR acr_d3eb79d5 S1 y S4)

## Reproducción
Con `## Fusión` y la `work_revision` vigente:
- S1: en el carril completo, `Resultado: omitida — sin señales` o `Resultado: omitida.` hacen que `FusionSatisfied()` devuelva `true`, aunque ese carril no admite omisión. En la Vía rápida, `omitida.` pasa sin motivo. Causa: `ParseFusion` (`domain/hcd_doc.go`) solo reconoce «omitida» al final o seguida de «:»; con otro separador lo toma por un informe.
- S4: sin línea `work_revision:` pero con `Resultado:`, `fusionStatus` (`domain/hcd_stage.go`) devuelve ««## Fusión» cita la revisión  en vez de la vigente …», con la revisión vacía. El comentario de `FusionSatisfied` promete un código de hallazgo que la función no devuelve.
Lo demuestra `go test ./domain/ -run TestHCD132 -count=1` (rojo antes del cambio).

## Alcance
Incluido: `ParseFusion` reconoce «omitida» seguida de cualquier separador que no sea letra ni dígito (`:`, `—`, `–`, `-`, `.`, `,`, `;`, espacio) y toma como motivo el resto sin esos separadores. `fusionStatus` da un mensaje propio cuando falta `work_revision`. Se corrige el comentario de `FusionSatisfied`. Prueba nueva en `domain/hcd132_fusion_omit_test.go`.
Excluido: cambiar los códigos `FUSION-MISSING`/`FUSION-INVALID` o sus severidades, las plantillas de skills y las guías (ya documentan `omitida: <motivo>`), y el fallo de `scripts/test_verify_docs.py` en macOS.

## ¿Qué pasa si no lo hacemos?
La puerta de fusión que estrena la v2.77.0 se puede saltar sin querer en la ceremonia completa escribiendo «omitida —» o «omitida.», y la Vía rápida acepta una omisión sin motivo. Además, el mensaje sin `work_revision` no dice qué falta.

## Alternativa más barata
Documentar que solo vale «omitida:». Se descarta: la regla la aplica el motor y un separador distinto no debe convertir una omisión en un informe válido.


## Aclaraciones
<!-- - [ ] Q1. pregunta abierta   ·   - [x] Q1. pregunta → respuesta -->


## Checklist
- [x] 1. `domain/hcd_doc.go` y `domain/hcd_stage.go`: «omitida» con cualquier separador es omisión y falta de `work_revision` con mensaje legible → `go test ./domain/ -run TestHCD132 -count=1` (rojo antes del cambio)
- [x] 2. Sin regresiones en la puerta de fusión y el motor HCD → `go test ./domain/ ./application/usecases/ ./adapters/primary/cli/hcd/ ./tests/contract/ ./tests/integration/ -count=1`

## Evidencia
<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->
- 2026-12-22 06:07 -05:00 · tarea 1 · rojo observado · caducada · `go test ./domain/ -run TestHCD132 -count=1` (salida 1)
      --- FAIL: TestHCD132FusionOmitidaConCualquierSeparador (0.00s)
          hcd132_fusion_omit_test.go:30: ParseFusion("omitida — sin señales") = omitted false, reason ""; want true, "sin señales"
          hcd132_fusion_omit_test.go:30: ParseFusion("omitida – sin señales") = omitted false, reason ""; want true, "sin señales"
          hcd132_fusion_omit_test.go:30: ParseFusion("omitida - sin señales") = omitted false, reason ""; want true, "sin señales"
          hcd132_fusion_omit_test.go:30: ParseFusion("Omitida, sin señales") = omitted false, reason ""; want true, "sin señales"
          hcd132_fusion_omit_test.go:30: ParseFusion("omitida.") = omitted false, reason ""; want true, ""
      --- FAIL: TestHCD132FusionPuertaRechazaOmisionesMalEscritas (0.00s)
          hcd132_fusion_omit_test.go:43: carril completo con "omitida — sin señales" no debe satisfacer la puerta
          hcd132_fusion_omit_test.go:43: carril completo con "omitida." no debe satisfacer la puerta
          hcd132_fusion_omit_test.go:43: carril completo con "omitida - sin señales" no debe satisfacer la puerta
          hcd132_fusion_omit_test.go:52: vía rápida con "omitida." (sin motivo) no debe satisfacer la puerta
          hcd132_fusion_omit_test.go:52: vía rápida con "omitida —" (sin motivo) no debe satisfacer la puerta
      --- FAIL: TestHCD132FusionSinWorkRevisionDaMensajeLegible (0.00s)
          hcd132_fusion_omit_test.go:70: mensaje sin work_revision = "«## Fusión» cita la revisión  en vez de la vigente e092b4417743"; debe nombrar work_revision y la vigente e092b4417743
      FAIL
      FAIL	mem/domain	0.438s
      FAIL
- 2026-12-22 06:07 -05:00 · tarea 1 · verde · caducada · `go test ./domain/ -run TestHCD132 -count=1` (salida 0)
      ok  	mem/domain	0.143s
- 2026-12-22 06:07 -05:00 · tarea 2 · verde · caducada · `go test ./domain/ ./application/usecases/ ./adapters/primary/cli/hcd/ ./tests/contract/ ./tests/integration/ -count=1` (salida 0)
      ok  	mem/domain	0.322s
      ok  	mem/application/usecases	50.328s
      ok  	mem/adapters/primary/cli/hcd	12.097s
      ok  	mem/tests/contract	103.896s
      ok  	mem/tests/integration	46.151s
- 2026-12-22 06:09 -05:00 · tarea 1 · verde · vigente · `go test ./domain/ -run TestHCD132 -count=1` (salida 0)
      ok  	mem/domain	0.267s
- 2026-12-22 06:09 -05:00 · tarea 2 · verde · vigente · `go test ./domain/ ./application/usecases/ ./adapters/primary/cli/hcd/ ./tests/contract/ ./tests/integration/ -count=1` (salida 0)
      ok  	mem/domain	0.274s
      ok  	mem/application/usecases	49.774s
      ok  	mem/adapters/primary/cli/hcd	11.531s
      ok  	mem/tests/contract	105.646s
      ok  	mem/tests/integration	46.653s

## Fusión
work_revision: 9f6d17b5128d
Huella: constitution_revision c6817f49005c · playbook_revision 7b71397043de
Resultado: omitida: Vía rápida sin señales (unas 15 líneas de producción en domain/hcd_doc.go, de 707 líneas, y domain/hcd_stage.go, de 678; sin imports internos nuevos ni ciclos).

## Siguiente
Cerrada con aprobación sobre la revisión 9f6d17b5128d.
