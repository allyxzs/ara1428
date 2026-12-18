# ARA 1428 — Spacesuit Systems

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Cada sistema do traje conferido antes de abrir a eclusa.

## O que faz

Simulador de sistemas e checklist de traje eva — ARA 1428 (Go, port 14280, 127.0.0.1 only).
Trilingual interface (EN/PT/ES, English default, saved preference).

## Saída da demo (determinística, offline)

```console
$ ./bin/ara1428 demo
{
  "input": {
    "planned_eva_min": 360,
    "systems": [
      {
        "name": "oxygen",
        "level_pct": 92,
        "rate_pct_per_hour": 11
      },
      {
        "name": "battery",
        "level_pct": 88,
        "rate_pct_per_hour": 12
      },
      {
        "name": "coolant_water",
        "level_pct": 95,
        "rate_pct_per_hour": 9
      },
      {
        "name": "co2_scrubber",
        "level_pct": 80,
        "rate_pct_per_hour": 10
      },
      {
        "name": "comms",
        "level_pct": 100,
        "rate_pct_per_hour": 4
      }
    ],
    "suit_pressure_kpa": 29.6,
    "leak_kpa_per_hour": 0.05
  },
  "result": {
    "verdict": "NO-GO",
    "endurance_min": 340,
    "limiting_system": "battery",
    "planned_eva_min": 360,
    "margin_min": -20,
    "systems": [
      {
        "name": "battery",
        "level_pct": 88,
        "hours_to_reserve": 5.7,
        "status": "caution"
      },
      {
        "name": "co2_scrubber",
        "level_pct": 80,
        "hours_to_reserve": 6,
        "status": "go"
      },
      {
        "name": "oxygen",
        "level_pct": 92,
        "hours_to_reserve": 6.5,
        "status": "go"
      },
      {
        "name": "coolant_water",
        "level_pct": 95,
        "hours_to_reserve": 8.3,
        "status": "go"
      },
      {
        "name": "comms",
        "level_pct": 100,
        "hours_to_reserve": 20,
        "status": "go"
      }
    ],
    "warnings": [
      "battery reaches reserve before EVA end"
    ],
    "warnings_count": 1,
    "assumptions": "endurance = first system reaching 20% reserve at stated drain rates"
  }
}
```

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```console
./bin/ara1428 demo
./bin/ara1428 check exemplo/suit.json
./bin/ara1428 grafico assets/grafico.svg
./bin/ara1428 serve   # http://127.0.0.1:14280
./bin/ara1428 --version
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1428","porta":14280}`
- `GET /api/demo` → demo input + result
- `POST /api/check` → JSON body as in `exemplo/suit.json`

## Testes

```console
make check
```

## Privacidade e limites

Local e privado: escuta só em 127.0.0.1, sem chamadas de rede, sem telemetria, só biblioteca padrão. Ajuda de planejamento com hipóteses simplificadas e declaradas — não substitui procedimentos profissionais, médicos, de engenharia ou de agência espacial. Dados da demo são fictícios.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
