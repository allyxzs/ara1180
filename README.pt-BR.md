<p align="center"><img src="assets/demo.gif" alt="ARA 1180 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1180 logo" width="120"></p>

# ARA 1180 — Companheiro de Luto

**Registros diários gentis, no seu ritmo — nada para consertar, só companhia.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1180/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1180 faz companhia gentil no luto: um registro diário curto (humor, energia, sono, se houve apoio), padrões suaves dos últimos dias, uma sequência de dias sem pressão, datas importantes que se aproximam e uma nota gentil para hoje. Não há nada para consertar nem etapa a alcançar.

- Dias em arcos concêntricos bege-dourados, cartões de vidro
- Registros de humor/energia/sono, sequência e datas importantes próximas
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1180](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1180 demo
./bin/ara1180 review exemplo/registros.json
./bin/ara1180 grafico assets/grafico.svg
./bin/ara1180 serve   # http://127.0.0.1:11800
make check
```

## Demo determinística

```text
ARA 1180 — Grief Companion (demo, 2026-12-17)
- 2026-12-17                   3/5  energy 3/5 · sleep 7.0h · support noted
- 2026-12-16                   3/5  energy 2/5 · sleep 6.5h · support noted
- 2026-12-15                   2/5  energy 2/5 · sleep 5.0h · no support noted
- 2026-12-14                   3/5  energy 3/5 · sleep 7.0h · support noted
- 2026-12-13                   3/5  energy 2/5 · sleep 6.5h · no support noted
- 2026-12-12                   2/5  energy 1/5 · sleep 6.0h · support noted
- 2026-12-11                   2/5  energy 2/5 · sleep 5.5h · no support noted
- Birthday                     in 19d  important date 2027-01-05
mean mood 2.57 · mean energy 2.14 · mean sleep 6.21h · streak 7d · support on 4/7 days
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

```json
{"checkins":[{"date":"2026-12-17","mood":3,"energy":2,"sleep_h":6.5,"support":true}],"important_dates":[{"label":"Birthday","date":"2027-01-05"}]}
```

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1180","porta":11800}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/review` | analisa seu JSON |

## Testes

Os testes cobrem a lógica principal, os três idiomas da interface (mesmas chaves i18n em EN/PT/ES, seletor, preferência salva, inglês padrão) e os três READMEs. `make check` roda os testes, regenera o gráfico e compara, e executa a demo e o exemplo.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:11800`, sem rede externa, sem CDN, sem telemetria, sem conta. Seus dados ficam nos arquivos que você fornece.

## Limites honestos

Limites honestos: um organizador local e privado. Não substitui apoio profissional, médico ou psicológico, e não oferece aconselhamento de crise. Se estiver insuportável, procure uma pessoa de confiança ou uma linha de apoio local do seu país.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
