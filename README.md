# GoLoom

![Go Version](https://img.shields.io/github/go-mod/go-version/sagar-shirwalkar/goloom?style=flat-square&logo=go&color=%2300ADD8)
[![Go Report Card](https://goreportcard.com/badge/github.com/sagar-shirwalkar/goloom?style=flat-square)](https://goreportcard.com/report/github.com/sagar-shirwalkar/goloom)
[![Coverage](https://img.shields.io/badge/coverage-77%25-b8d323?style=flat-square&label=Coverage)](https://pkg.go.dev/github.com/sagar-shirwalkar/goloom)
[![GitHub tag](https://img.shields.io/github/tag/sagar-shirwalkar/goloom?include_prereleases=&sort=semver&color=fbd12b&style=flat-square&label=Tag)](https://github.com/sagar-shirwalkar/goloom/releases/)
![GitHub code size](https://img.shields.io/github/languages/code-size/sagar-shirwalkar/goloom?style=flat-square&label=Code%20Size)
[![Issues](https://img.shields.io/github/issues/sagar-shirwalkar/goloom?style=flat-square&color=21ca26&label=Issues)](https://github.com/sagar-shirwalkar/goloom/issues)
[![License](https://img.shields.io/github/license/sagar-shirwalkar/goloom?style=flat-square&color=bd2bfb&label=License)](#license)

**GoLoom** is a schema-first code generator for Go. It "weaves" language-agnostic JSON definitions into clean, formatted Go structs and interfaces.

It is designed to be versatile: use it to generate standard public DTOs for your API, **OR** use it as the architect for **[GoBoilr](https://github.com/sagar-shirwalkar/goboilr)** to generate rich domain models with encapsulation, accessors, and constructors.

## Features

* **Schema-First Design:** Define your data models in simple JSON files.
* **Zero Dependencies:** Built entirely with the standard library (`encoding/json`, `text/template`, `go/format`).
* **Dual Mode:**
  * **Standard Mode:** Generates public structs with JSON tags (perfect for APIs).
  * **GoBoilr Mode:** 
  Generates private fields with `gen` tags and constructor comments (perfect for Domain Logic).
* **Advanced Features:** Supports struct embedding, interface generation, and custom imports.

## Installation

```bash
go install github.com/sagar-shirwalkar/goloom@latest
```

## Usage

### 1. Standard Mode (Public DTOs)

Use GoLoom to generate standard structs for JSON unmarshalling/marshalling.

Input (`api_schema.json`):

```json
{
  "package": "dtos",
  "structs": [
    {
      "name": "UserResponse",
      "comment": "UserResponse is sent to the API client.",
      "fields": [
        { "name": "ID", "type": "string", "json_name": "id" },
        { "name": "Email", "type": "string", "json_name": "email" },
        { "name": "IsActive", "type": "bool", "json_name": "is_active" }
      ]
    }
  ]
}
```

Command:

```bash
GoLoom -in api_schema.json -out dtos/user.go
```

Output:

```go
package dtos

// UserResponse is sent to the API client.
type UserResponse struct {
    ID       string `json:"id"`
    Email    string `json:"email"`
    IsActive bool   `json:"is_active"`
}
```

### 2. GoBoilr Mode (Domain Logic)

Use GoLoom to prepare files for **GoBoilr**. By adding `goboilr` tags, GoLoom automatically privatizes the fields to ensure encapsulation and adds the necessary tags/comments.

[![sagar-shirwalkar - goboilr](https://img.shields.io/static/v1?label=sagar-shirwalkar&message=GoBoilr&color=fbd12b&logo=github&style=flat-square)](https://github.com/sagar-shirwalkar/goboilr "Go to GitHub repo")

Input (`domain_schema.json`):

```json
{
  "package": "models",
  "imports": ["time"],
  "structs": [
    {
      "name": "ServerConfig",
      "goboilr_constructor": true,
      "fields": [
        { 
          "name": "Host", 
          "type": "string", 
          "json_name": "host", 
          "goboilr": ["get"] 
        },
        { 
          "name": "Timeout", 
          "type": "time.Duration", 
          "json_name": "timeout", 
          "goboilr": ["get", "set", "val"] 
        }
      ]
    }
  ]
}
```

Command:

```bash
GoLoom -in domain_schema.json -out models/config.go
```

Output:

```go
package models

import "time"

// gen:new
type ServerConfig struct {
    host    string        `json:"host" gen:"get"`
    timeout time.Duration `json:"timeout" gen:"get,set,val"`
}
```

You can then run `GoBoilr -file models/config.go` to generate the accessors and constructors.

## Schema reference
## Schema Reference

The root object of your JSON file.

| Field | Type | Description |
| :--- | :--- | :--- |
| `package` | `string` | The Go package name (e.g., "models"). |
| `imports` | `[]string` | List of packages to import (e.g., `["time", "encoding/json"]`). |
| `interfaces`| `[]Object` | List of Interface definitions. |
| `structs` | `[]Object` | List of Struct definitions. |

### Struct Definition

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | `string` | Name of the struct. |
| `comment` | `string` | Comment to appear above the struct. |
| `embed` | `[]string` | Structs to embed (e.g., `["BaseModel"]`). |
| `goboilr_constructor` | `bool` | If true, adds `// gen:new` for GoBoilr. |
| `fields` | `[]Object` | List of fields. |

### Field Definition

| Field | Type | Description |
| :--- | :--- | :--- |
| `name` | `string` | The name of the field (e.g., "Timeout"). |
| `type` | `string` | The Go type (e.g., "int", "*User", "time.Time"). |
| `json_name` | `string` | The value for the `json:"..."` tag. |
| `goboilr` | `[]string` | Tags for GoBoilr (e.g., `["get", "set"]`). **Side effect:** Forces field to be lowercase (private). |
| `private` | `bool` | If true, forces field to be lowercase (private) even without GoBoilr tags. |

## Documentation

[![view - Documentation](https://img.shields.io/badge/view-Documentation-fbd12b?style=for-the-badge)](/docs/ "Go to project documentation")

## License

Released under [MIT](/LICENSE) by [@sagar-shirwalkar](https://github.com/sagar-shirwalkar)
