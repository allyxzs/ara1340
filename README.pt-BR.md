<p align="center"><img src="assets/demo.gif" alt="ARA 1340 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1340 logo" width="120"></p>

# ARA 1340 — Curador de Cinema Clássico

**Uma marquise preto e dourado para o seu acervo de cinema clássico — programa, lacunas e fila de restauração, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1340/actions/workflows/ci.yml/badge.svg)

> ARA 1340 · Curador de Cinema Clássico — seleciona e contextualiza acervos de cinema clássico (família ARA 13xx)

## O que faz

O ARA 1340 faz a curadoria de um catálogo de cinema clássico que você fornece (título, ano, diretor, país, gênero, duração, estado da cópia, importância 0–10):

- **Seleção de programa** sob orçamento de minutos com heurística gulosa determinística documentada: valor = importância + 2,5 por década nova + 2 por gênero novo + 2 por país novo, descontado por √(duração/90); desempate por importância, ano mais antigo e título A–Z. O programa é exibido em ordem cronológica de exibição, com nota de contexto gerada por filme.
- **Notas por década** (títulos no acervo × no programa, por década).
- **Lacunas do acervo**: décadas ausentes dentro do intervalo do catálogo, gêneros ausentes de uma prateleira canônica (adventure, animation, comedy, documentary, drama, horror, musical, noir, romance, western) e décadas frágeis com um único título.
- **Fila de restauração**: cópias fair/fragile/critical ordenadas por prioridade = severidade × (1 + importância/10).
- Interface trilíngue EN (padrão) / PT / ES com preferência salva, UI marquise de cinema preto e dourado com lâmpadas em perseguição e cartazera.
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código. Só biblioteca padrão do Go, zero dependências.

## Interface

![ARA 1340](assets/print.png)

## Gráfico gerado pelo próprio código

![grafico](assets/grafico.svg)

## Demo (determinística, offline, data de referência 2026-12-17)

O catálogo demo traz clássicos de domínio público com dados aproximados declarados:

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

## Como rodar

```sh
./bin/ara1340 demo                          # demo determinística
./bin/ara1340 curate exemplo/catalogo.json  # curadoria do seu catálogo JSON
./bin/ara1340 grafico assets/grafico.svg    # regenera o gráfico
./bin/ara1340 serve                         # http://127.0.0.1:13400
./bin/ara1340 --version
make check                                  # vet + testes + diff do gráfico + demo + exemplo
```

JSON de entrada: `{"budget_minutes":480,"films":[{"title":"Nosferatu","year":1922,"director":"F. W. Murnau","country":"Germany","genre":"horror","duration_min":94,"copy_state":"critical","importance":9.8}]}` — copy_state é um de `excellent|good|fair|fragile|critical`.

## API (só local, 127.0.0.1:13400)

- `GET /api/health` → `{"ok":true,"agente":"ara1340","porta":13400}`
- `GET /api/demo` → curadoria demo em JSON
- `POST /api/curate` → corpo como acima; retorna programa, notas por década, lacunas e fila de restauração

## Testes

`go test ./...` (ou `make test`): orçamento respeitado, programa cronológico, preferência por diversidade, lacunas, ordem de restauração, validação, determinismo, API HTTP e checagens trilíngues (dicionários EN/PT/ES com o mesmo conjunto de chaves, seletor de idioma + localStorage, três READMEs linkados).

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:13400`, sem rede externa, sem CDN, sem telemetria. Seu catálogo nunca sai da sua máquina.

## Limites honestos

A seleção é uma heurística sobre os dados fornecidos — não julga mérito artístico além das suas notas de importância, e a escolha gulosa não é um ótimo comprovado. Estados de cópia e importância são entradas do curador, não medições. A demo usa clássicos de domínio público com dados aproximados (durações/anos arredondados); confira nos registros do seu acervo antes de programar uma sessão real.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
