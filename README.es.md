<p align="center"><img src="assets/demo.gif" alt="ARA 1180 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1180 logo" width="120"></p>

# ARA 1180 — Compañero de Duelo

**Registros diarios amables, a tu ritmo: nada que arreglar, solo compañía.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1180/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1180 acompaña con amabilidad en el duelo: un registro diario corto (ánimo, energía, sueño, si hubo apoyo), patrones suaves de los últimos días, una racha de días sin presión, fechas importantes cercanas y una nota amable para hoy. No hay nada que arreglar ni etapa que alcanzar.

- Días en arcos concéntricos beige-dorados, tarjetas de cristal
- Registros de ánimo/energía/sueño, racha y fechas importantes cercanas
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1180](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1180 demo
./bin/ara1180 review exemplo/registros.json
./bin/ara1180 grafico assets/grafico.svg
./bin/ara1180 serve   # http://127.0.0.1:11800
make check
```

## Demo determinista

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

## Ejemplo de entrada

Ver [`exemplo/`](exemplo/): datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

```json
{"checkins":[{"date":"2026-12-17","mood":3,"energy":2,"sleep_h":6.5,"support":true}],"important_dates":[{"label":"Birthday","date":"2027-01-05"}]}
```

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1180","porta":11800}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/review` | analiza tu JSON |

## Pruebas

Las pruebas cubren la lógica principal, los tres idiomas de la interfaz (mismas claves i18n en EN/PT/ES, selector, preferencia guardada, inglés predeterminado) y los tres README. `make check` ejecuta las pruebas, regenera el gráfico y lo compara, y corre la demo y el ejemplo.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:11800`, sin red externa, sin CDN, sin telemetría, sin cuenta. Tus datos quedan en los archivos que aportas.

## Límites honestos

Límites honestos: un organizador local y privado. No sustituye el apoyo profesional, médico o psicológico, y no ofrece asesoramiento en crisis. Si se vuelve insoportable, busca a una persona de confianza o una línea de apoyo local de tu país.

## Licencia

MIT — ver [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
