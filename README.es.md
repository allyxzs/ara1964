# ara1964 · Thai Flavor Balance Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Un laboratorio de balanza para dulce, ácido, salado y picante en la cocina tailandesa.**

## Qué hace

Parte del perfil de un plato clásico tailandés (tom yum, pad thai, curry verde, som tam, massaman), ajusta los niveles objetivo de dulce/ácido/salado/picante de 0 a 10 y obtén cantidades ajustadas de salsa de pescado, lima, azúcar, chile y tamarindo para tus porciones, con nota de equilibrio frente al perfil clásico.

La interfaz web es totalmente trilingüe (inglés por defecto, portugués y español en el selector, preferencia guardada en localStorage).

## Demo (determinista, sin conexión)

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

![Captura de la interfaz](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1964 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1964 serve        # http://127.0.0.1:19640
./bin/ara1964 --version
make check
```

## API

API JSON local en el mismo puerto (`127.0.0.1:19640`):

| Route | Description |
|---|---|
| `GET /` | Trilingual web UI (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1964","porta":19640}` |
| `GET /api/demo` | Deterministic demo result |
| `POST /api/balance` | Main command with a JSON body like `exemplo/balance.json` |

## Pruebas

Comprobación completa (pruebas, diff del gráfico, demo y comando de ejemplo) en una copia limpia:

```bash
make check
```

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1`, sin telemetría, sin CDN y sin llamadas de red externas. Cero dependencias — solo biblioteca estándar.

## Límites honestos

Límites honestos: los perfiles son puntos de partida de recetas comunes; limas, chiles y salsas de pescado varían mucho, así que prueba y ajusta poco a poco en la cocina.

## Licencia

MIT — ver [LICENSE](LICENSE).
