# 🧩 2g2g-template-plugin

Dépôt modèle officiel pour développer et compiler facilement des plugins WebAssembly (`.wasm`) compatibles avec **[2g2g](https://github.com/ysamu-dev/2g2g)** (*Go2Get + Get2Go*).

Grâce à **Extism**, vous pouvez écrire vos plugins dans le langage de votre choix (**Go, Rust, JavaScript/TypeScript, Python, C, Zig...**). Le moteur `2g2g` exécute le fichier `.wasm` compilé sans aucune dépendance externe sur la machine hôte.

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
├── go/              # Exemple de plugin TinyGo + mini-SDK wrapper
│   ├── sdk/
│   │   └── sdk.go
│   ├── go.mod
│   └── main.go
├── rust/            # Exemple de plugin Rust (Cargo)
│   ├── Cargo.toml
│   └── src/lib.rs
└── README.md
```

---

## 🚀 Démarrage rapide

### 1. Cloner le template
Cliquez sur **"Use this template"** sur GitHub, clonez votre dépôt, et conservez uniquement le dossier du langage choisi à la racine (ou travaillez directement dans son sous-dossier) :

```bash
git clone https://github.com
cd mon-plugin-2g2g
```

### 2. Compiler en `.wasm` (Windows, macOS, Linux)
À la racine du projet contenant votre code (`go.mod`, `Cargo.toml`, `package.json`, etc.) :

```bash
task build
```
*(Ou depuis la racine du template multi-langages : `task build SRC_DIR=go` ou `task build SRC_DIR=rust`.)*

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

Quel que soit le langage utilisé pour créer le plugin, `2g2g` communique avec lui via **Extism** en échangeant du **JSON** :

### Fonctions exportables
Votre module `.wasm` doit exporter au moins l'une des fonctions suivantes selon son rôle dans le flux ETL :

| Fonction exportée | Étape du flux | Rôle |
| :--- | :--- | :--- |
| `parse` | `from` | Convertit les octets bruts d'un fichier en liste d'objets pivot |
| `aggregate` | `to.aggregate` | Fusionne plusieurs jeux de données (`merge`, `upsert` custom...) |
| `transform` | `to.pipeline` | Transforme, filtre ou enrichit les données |
| `serialize` | `to.file` | Formate les données finales avant écriture sur disque |

### Format des données reçues (Input)
Le moteur `2g2g` passe un objet JSON contenant les données courantes et les `params` définis dans le YAML :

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
Le plugin retourne simplement la nouvelle structure JSON (ex: la liste d'items modifiée) via la sortie standard du PDK Extism (`pdk.OutputJSON` en Go, `Json(...)` en Rust, `Host.outputString(...)` en JS).

---

## 💡 Exemple en Go (TinyGo + SDK inclus)

```go
package main

import "https://github.com/..."

type MaskParams struct {
	Fields []string `json:"fields"`
}

func maskFields(items []map[string]any, params MaskParams) ([]map[string]any, error) {
	for _, item := range items {
		for _, field := range params.Fields {
			if _, exists := item[field]; exists {
				item[field] = "***"
			}
		}
	}
	return items, nil
}

//go:wasmexport transform
func transform() int32 {
	return sdk.RunTransform(maskFields)
}

func main() {}
```

---

## 📄 Licence

MIT
