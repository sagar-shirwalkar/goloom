package main

type Schema struct {
	Package    string         `json:"package"`
	Imports    []string       `json:"imports"`
	Interfaces []InterfaceDef `json:"interfaces"`
	Structs    []StructDef    `json:"structs"`
}

type InterfaceDef struct {
	Name    string      `json:"name"`
	Methods []MethodDef `json:"methods"`
}

type MethodDef struct {
	Name    string   `json:"name"`
	Params  []string `json:"params"`
	Returns []string `json:"returns"`
}

type StructDef struct {
	Name               string     `json:"name"`
	Comment            string     `json:"comment"`
	GoBoilrConstructor bool       `json:"goboilr_constructor"`
	Embed              []string   `json:"embed"`
	Fields             []FieldDef `json:"fields"`
}

type FieldDef struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	JSONName string   `json:"json_name"`
	GoBoilr  []string `json:"goboilr"`
	Private  bool     `json:"private"` // NEW: Explicitly request private field
}
