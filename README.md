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
├── Taskfile.yml     # Build générique multi-OS, tests & optimisation wasm-opt
├── go/              # Exemple de plugin TinyGo (extism/go-pdk)
│   ├── go.mod
│   ├── main.go      # Logique métier pure (100 % testable via `go test`)
│   ├── main_test.go # Tests unitaires Go natifs
│   └── wasm.go      # Point d'entrée Wasm (`//go:build wasi`)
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
git clone https://github.com/votre-user/mon-plugin-2g2g.git
cd mon-plugin-2g2g
```

### 2. Tester et compiler en `.wasm` (Windows, macOS, Linux)
Depuis la racine du template :

```bash
# Lancer les tests unitaires Go natifs
task test:go

# Compiler le plugin Go par défaut vers plugin.wasm
task build

# Ou compiler le plugin Rust
task build SRC_DIR=rust
```

### 3. Optimiser la taille du binaire `.wasm` (Optionnel)
Pour compresser le `.wasm` généré (30 à 60 % plus léger) via **Binaryen (`wasm-opt`)** :

```bash
# Télécharge automatiquement wasm-opt pour votre OS et CPU dans .bin/
task install:wasm-opt

# Optimise plugin.wasm
task optimize
```

### 4. Utiliser le plugin dans `2g2g`
Référencez le fichier `.wasm` dans votre fichier de configuration `config.yaml` :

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

## 💡 Exemple en Go (Séparation Logique / Wasm)

Pour pouvoir exécuter `go test` sous Windows/macOS/Linux sans erreur de compilation liée aux imports WASI, la logique métier est isolée dans `go/main.go` et le pont Extism dans `go/wasm.go` :

**`go/main.go` (Logique métier pure) :**
```go
package main

import "fmt"

type MaskParams struct {
	Fields      []string `json:"fields"`
	Replacement string   `json:"replacement"`
}

type Envelope struct {
	Data   []map[string]any `json:"data"`
	Params MaskParams       `json:"params"`
}

func maskFields(items []map[string]any, params MaskParams) ([]map[string]any, error) {
	if len(params.Fields) == 0 {
		return nil, fmt.Errorf("le paramètre 'fields' est obligatoire")
	}
	mask := params.Replacement
	if mask == "" {
		mask = "***"
	}
	for _, item := range items {
		for _, field := range params.Fields {
			if _, exists := item[field]; exists {
				item[field] = mask
			}
		}
	}
	return items, nil
}

func main() {}
```

**`go/wasm.go` (Point d'entrée WebAssembly) :**
```go
//go:build wasip1 || wasi

package main

import pdk "github.com/extism/go-pdk"

//go:wasmexport transform
func transform() int32 {
	var env Envelope
	if err := pdk.InputJSON(&env); err != nil {
		pdk.SetError(err)
		return 1
	}

	result, err := maskFields(env.Data, env.Params)
	if err != nil {
		pdk.SetError(err)
		return 1
	}

	if err := pdk.OutputJSON(result); err != nil {
		pdk.SetError(err)
		return 1
	}
	return 0
}
```

---

## 📄 Licence

MIT
