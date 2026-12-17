<p align="center"><img src="assets/demo.gif" alt="ARA 1340 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1340 logo" width="120"></p>

# ARA 1340 — Curador de Cine Clásico

**Una marquesina negro y dorado para tu archivo de cine clásico — programa, vacíos y cola de restauración, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1340/actions/workflows/ci.yml/badge.svg)

> ARA 1340 · Curador de Cinema Clássico — seleciona e contextualiza acervos de cinema clássico (família ARA 13xx)

## Qué hace

ARA 1340 hace la curaduría de un catálogo de cine clásico que tú aportas (título, año, director, país, género, duración, estado de la copia, importancia 0–10):

- **Selección de programa** bajo un presupuesto de minutos con una heurística voraz determinista documentada: valor = importancia + 2,5 por década nueva + 2 por género nuevo + 2 por país nuevo, descontado por √(duración/90); desempate por importancia, año más antiguo y título A–Z. El programa se muestra en orden cronológico de proyección, con una nota de contexto generada por película.
- **Notas por década** (títulos en el archivo × en el programa, por década).
- **Vacíos del archivo**: décadas ausentes dentro del intervalo del catálogo, géneros ausentes de una estantería canónica (adventure, animation, comedy, documentary, drama, horror, musical, noir, romance, western) y décadas frágiles con un solo título.
- **Cola de restauración**: copias fair/fragile/critical ordenadas por prioridad = severidad × (1 + importancia/10).
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada, UI marquesina de cine negro y dorado con bombillas en persecución y cartelera.
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código. Solo biblioteca estándar de Go, cero dependencias.

## Interfaz

![ARA 1340](assets/print.png)

## Gráfico generado por el propio código

![grafico](assets/grafico.svg)

## Demo (determinista, sin conexión, fecha de referencia 2026-12-17)

El catálogo demo trae clásicos de dominio público con datos aproximados declarados:

```
$ ./bin/ara1340 demo
ARA 1340 — Classic Cinema Curator (demo, 2026-12-17)
budget 480 min · used 480 · remaining 0 · catalog 14 · mean importance 9.21 · diversity 34.5
- 1902  A Trip to the Moon       Georges Méliès     France   adventure   13 min  copy fragile   imp 9.5  score 42.10
- 1922  Nosferatu                F. W. Murnau       Germany  horror      94 min  copy critical  imp 9.8  score 15.95
- 1942  Casablanca               Michael Curtiz    USA      romance    102 min  copy excellent imp 9.6  score 10.90
...
gaps: missing decades [1910] · missing genres animation,documentary,noir · thin decades []
restoration queue:
  ! 1922 Nosferatu                copy critical  imp 9.8 priority 7.92
```

## Cómo ejecutar

```sh
./bin/ara1340 demo                          # demo determinista
./bin/ara1340 curate exemplo/catalogo.json  # curaduría de tu catálogo JSON
./bin/ara1340 grafico assets/grafico.svg    # regenera el gráfico
./bin/ara1340 serve                         # http://127.0.0.1:13400
./bin/ara1340 --version
make check                                  # vet + pruebas + diff del gráfico + demo + ejemplo
```

JSON de entrada: `{"budget_minutes":480,"films":[{"title":"Nosferatu","year":1922,"director":"F. W. Murnau","country":"Germany","genre":"horror","duration_min":94,"copy_state":"critical","importance":9.8}]}` — copy_state es uno de `excellent|good|fair|fragile|critical`.

## API (solo local, 127.0.0.1:13400)

- `GET /api/health` → `{"ok":true,"agente":"ara1340","porta":13400}`
- `GET /api/demo` → curaduría demo en JSON
- `POST /api/curate` → cuerpo como arriba; devuelve programa, notas por década, vacíos y cola de restauración

## Pruebas

`go test ./...` (o `make test`): presupuesto respetado, programa cronológico, preferencia por diversidad, vacíos, orden de restauración, validación, determinismo, API HTTP y comprobaciones trilingües (diccionarios EN/PT/ES con el mismo conjunto de claves, selector de idioma + localStorage, tres README enlazados).

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:13400`, sin red externa, sin CDN, sin telemetría. Tu catálogo nunca sale de tu máquina.

## Límites honestos

La selección es una heurística sobre los datos aportados — no juzga mérito artístico más allá de tus notas de importancia, y la elección voraz no es un óptimo demostrado. Los estados de copia y la importancia son entradas del curador, no mediciones. La demo usa clásicos de dominio público con datos aproximados (duraciones/años redondeados); verifícalos en los registros de tu archivo antes de programar una sesión real.

## Licencia

MIT © 2026 allyxzs — ver [LICENSE](LICENSE).
