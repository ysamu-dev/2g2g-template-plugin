

# 🧩 2g2g-template-plugin

Dépôt modèle officiel pour développer et compiler facilement des plugins WebAssembly (`.wasm`) compatibles avec **2g2g** (*Go2Get + Get2Go*).

Grâce à **Extism**, vous pouvez écrire vos plugins dans le langage de votre choix (**Go, Rust, JavaScript/TypeScript, Python, C, Zig...**) en utilisant directement les **PDKs (Plugin Development Kits)** officiels d'Extism. Le moteur `2g2g` exécute ensuite le fichier `.wasm` compilé sans aucune dépendance externe sur la machine hôte.

---

## 📋 Prérequis

1. **[Task (go-task)](https://taskfile.dev)** : pour exécuter le build générique multi-OS (`task build`) sous Windows, macOS ou Linux. *(Optionnel en Go 1.24+ via `go tool task`)*
2. **L'outil de compilation de votre langage cible :**
   * **Go :** [TinyGo](https://tinygo.org) + [PDK Extism](https://github.com/extism/go-pdk)
   * **Rust :** `cargo` avec la cible `wasm32-wasip1` (`rustup target add wasm32-wasip1`) + crate [extism-rust](https://github.com/extism/rust-pdk)
   * **JavaScript / TypeScript :** Node.js + CLI [extism-js](https://github.com/extism/js-pdk)
   * **Python :** CLI [extism-py](https://github.com/extism/python-pdk)
   * *Autres langages supportés : voir la documentation officielle [Extism](https://extism.org/docs/concepts/pdk).*

---

## 📁 Structure du dépôt

```text
2g2g-template-plugin/
├── Taskfile.yml     # Build générique multi-OS avec auto-détection du langage
├── go/              # Exemple de plugin TinyGo (extism/go-pdk)
│   ├── go.mod
│   └── main.go
├── rust/            # Exemple de plugin Rust (extism-pdk)
│   ├── Cargo.toml
│   └── src/lib.rs
└── README.md
```

---

## 🚀 Démarrage rapide

### 1. Cloner le template
Cliquez sur **"Use this template"** sur GitHub, clonez votre dépôt, et conservez uniquement le dossier du langage choisi (ou travaillez directement dans son sous-dossier) :

```bash
git clone https://github.com/ysamu-dev/2g2g-template-plugin
cd mon-plugin-2g2g
```

### 2. Compiler en `.wasm` (Windows, macOS, Linux)
Depuis la racine du template :

```bash
# Compile le plugin Go par défaut vers plugin.wasm
task build

# Ou compile le plugin Rust
task build SRC_DIR=rust
```

Cette commande génère un fichier **`plugin.wasm`** prêt à l'emploi.

### 3. Utiliser le plugin dans `2g2g`
Référencez le fichier `.wasm` dans votre fichier de configuration `pipeline.yaml` :

```yaml
from:
  - "data/users_*.json"

to:
  file: "output/clean_users.json"
  pipeline:
    - action: "./plugins/plugin.wasm"
      params:
        fields: ["email", "password"]
```

---

## 🔌 Contrat d'interface universel (JSON)

Quel que soit le langage utilisé, `2g2g` communique avec le plugin via **Extism** en échangeant des structures **JSON** :

### Fonctions exportables
Votre module `.wasm` doit exporter au moins l'une des fonctions suivantes selon son rôle dans le flux ETL :

| Fonction exportée | Étape du flux | Rôle |
| :--- | :--- | :--- |
| `parse` | `from` | Convertit les octets bruts d'un fichier en liste d'objets pivot |
| `aggregate` | `to.aggregate` | Fusionne plusieurs jeux de données (`merge`, `upsert` custom...) |
| `transform` | `to.pipeline` | Transforme, filtre ou enrichit les données |
| `serialize` | `to.file` | Formate les données finales avant écriture sur disque |

### Format des données reçues (Input)
Le moteur `2g2g` envoie une enveloppe JSON contenant les données courantes (`data`) et les paramètres du YAML (`params`) :

```json
{
  "data": [
    { "id": 1, "name": "Alice", "email": "alice@example.com" }
  ],
  "params": {
    "fields": ["email"]
  }
}
```

### Format de retour attendu (Output)
Le plugin retourne simplement la nouvelle structure JSON (ex: la liste d'items modifiée) via la sortie standard de son PDK Extism (`pdk.OutputJSON` en Go, `Json(...)` en Rust, `Host.outputString(...)` en JS).

---

## 💡 Exemples minimalistes avec les PDKs Extism

### Go (`go/main.go`)
```go
package main

import pdk "https://github.com/..."

type Envelope struct {
	Data   []map[string]any `json:"data"`
	Params struct {
		Fields      []string `json:"fields"`
		Replacement string   `json:"replacement"`
	} `json:"params"`
}

//go:wasmexport transform
func transform() int32 {
	var env Envelope
	if err := pdk.InputJSON(&env); err != nil {
		pdk.SetError(err)
		return 1
	}

	mask := env.Params.Replacement
	if mask == "" {
		mask = "***"
	}

	for _, item := range env.Data {
		for _, field := range env.Params.Fields {
			if _, exists := item[field]; exists {
				item[field] = mask
			}
		}
	}

	if err := pdk.OutputJSON(env.Data); err != nil {
		pdk.SetError(err)
		return 1
	}
	return 0
}

func main() {}
```

### Rust (`rust/src/lib.rs`)
```rust
use extism_pdk::*;
use serde::Deserialize;
use serde_json::Value;

#[derive(Deserialize)]
struct MaskParams {
    fields: Vec<String>,
    replacement: Option<String>,
}

#[derive(Deserialize)]
struct Envelope {
    data: Vec<serde_json::Map<String, Value>>,
    params: MaskParams,
}

#[plugin_fn]
pub fn transform(Json(mut env): Json<Envelope>) -> FnResult<Json<Vec<serde_json::Map<String, Value>>>> {
    let mask = env.params.replacement.unwrap_or_else(|| "***".to_string());

    for item in &mut env.data {
        for field in &env.params.fields {
            if item.contains_key(field) {
                item.insert(field.clone(), Value::String(mask.clone()));
            }
        }
    }

    Ok(Json(env.data))
}
```

---

## 📄 Licence

MIT
