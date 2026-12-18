# ara1964 · Thai Flavor Balance Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Um laboratório de balança para doce, azedo, salgado e picante na cozinha tailandesa.**

## O que faz

Parta do perfil de um prato clássico tailandês (tom yum, pad thai, curry verde, som tam, massaman), ajuste os níveis-alvo de doce/azedo/salgado/picante de 0 a 10 e receba quantidades ajustadas de molho de peixe, limão, açúcar, pimenta e tamarindo para as suas porções, com nota de equilíbrio frente ao perfil clássico.

A interface web é totalmente trilíngue (inglês padrão, português e espanhol no seletor, preferência salva em localStorage).

## Demo (determinística, offline)

```bash
./bin/ara1964 demo
./bin/ara1964 balance exemplo/balance.json
```

```json
{
  "dish": "pad_thai",
  "servings": 2,
  "fish_sauce_ml": 60,
  "lime_ml": 50,
  "sugar_g": 40,
  "chili_g": 8,
  "tamarind_ml": 60,
  "balance_score": 100,
  "dominant": "sweet",
  "warnings": []
}
```

![Print da interface](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1964 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1964 serve        # http://127.0.0.1:19640
./bin/ara1964 --version
make check
```

## API

API JSON local na mesma porta (`127.0.0.1:19640`):

| Route | Description |
|---|---|
| `GET /` | Trilingual web UI (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1964","porta":19640}` |
| `GET /api/demo` | Deterministic demo result |
| `POST /api/balance` | Main command with a JSON body like `exemplo/balance.json` |

## Testes

Checagem completa (testes, diff do gráfico, demo e comando de exemplo) numa cópia limpa:

```bash
make check
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1`, sem telemetria, sem CDN e sem chamadas de rede externas. Zero dependências — só biblioteca padrão.

## Limites honestos

Limites honestos: os perfis são pontos de partida de receitas comuns; limões, pimentas e molhos de peixe variam muito, então prove e ajuste aos poucos no fogão.

## Licença

MIT — veja [LICENSE](LICENSE).
