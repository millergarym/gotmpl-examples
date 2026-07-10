package main

import (
	"log"
	"os"

	"github.com/millergarym/gotmpl/text/template"
)

func main() {
	tmpl, err := template.New(
		"root",
		template.WithDynamicScopedVars(), // <-- opt-in
	).
		Parse(`
{{- $F := . -}}T0 invokes T1: ({{template "T1"}}){{"\n"}}
{{- define "T1"}}T1 invokes T2: ({{template "T2"}}){{end -}}
{{- define "T2"}}This is T2. F = {{$F}}{{end -}}
`)
	if err != nil {
		log.Fatal(err)
	}
	tmpl.Execute(os.Stdout, "hw")
}
