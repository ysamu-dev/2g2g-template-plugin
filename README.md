# 🧩 2g2g-template-plugin

Dépôt modèle officiel pour développer facilement des plugins WebAssembly (`.wasm`) compatibles avec **[2g2g](https://github.com/ysamu-dev/2g2g)** (*Go2Get + Get2Go*).

Ce template embarque un mini-SDK basé sur **Extism PDK** et **TinyGo** qui masque toute la gestion mémoire bas niveau : vous n'avez plus qu'à écrire votre logique métier en Go pur.

---

## 📋 Prérequis

Pour compiler un plugin vers WebAssembly, installez :
1. **Go** (1.23+)
2. **TinyGo** (recommandé pour générer des binaires `.wasm` légers et rapides) :
   * **macOS :** `brew tap tinygo-org/tools && brew install tinygo`
   * **Linux / Windows :** Voir la [documentation officielle TinyGo](https://tinygo.org)

---

## 📁 Structure du projet

```text
2g2g-template-plugin/
├── sdk/
│   └── sdk.go       # Wrapper Extism (décodage JSON data + params, gestion des erreurs)
├── main.go          # Exemple de plugin prêt à l'emploi (masquage de champs sensibles)
├── Makefile         # Commandes rapides (make build, make clean)
├── go.mod           # Dépendance vers https://github.com
└── README.md
```

---

## 🚀 Démarrage rapide

### 1. Créer votre dépôt
Cliquez sur le bouton **"Use this template"** sur GitHub, puis clonez votre nouveau dépôt :

```bash
git clone git@github.com:ysamu-dev/2g2g-template-plugin.git
cd mon-plugin-2g2g
go mod tidy
```

### 2. Compiler le plugin en `.wasm`
```bash
make build
```
Cette commande génère le fichier `plugin.wasm` à la racine du projet via :
```bash
tinygo build -o plugin.wasm -target wasi main.go
```

### 3. Utiliser le plugin dans `2g2g`
Référencez simplement le fichier `.wasm` compilé dans votre configuration `pipeline.yaml` :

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

## 🛠️ Écrire votre propre logique

Dans `main.go`, définissez la structure de vos paramètres YAML et votre fonction de transformation typée :

```go
package main

import "https://github.com/..."

// 1. Structure correspondant au bloc `params:` du YAML
type MyParams struct {
	Fields []string `json:"fields"`
}

// 2. Logique métier pure
func myTransform(items []map[string]any, params MyParams) ([]map[string]any, error) {
	for _, item := range items {
		for _, field := range params.Fields {
			if _, exists := item[field]; exists {
				item[field] = "***"
			}
		}
	}
	return items, nil
}

// 3. Point d'entrée exporté vers le runtime 2g2g
//go:wasmexport transform
func transform() int32 {
	return sdk.RunTransform(myTransform)
}

func main() {}
```

### Fonctions exportables supportées par `2g2g`
Selon le rôle de votre plugin dans le flux ETL, vous pouvez exporter l'une des fonctions suivantes :
* `parse` : Pour ajouter un format de fichier en entrée (`from`).
* `aggregate` : Pour définir une stratégie de fusion personnalisée (`to.aggregate`).
* `transform` : Pour ajouter une étape de traitement dans le pipeline (`to.pipeline`).
* `serialize` : Pour ajouter un format de sortie (`to.file`).

---

## 📄 Licence

MIT
