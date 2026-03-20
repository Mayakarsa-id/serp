package main

import (
	"strings"
	"embed"
	"html/template"
	"net/http"
	"strconv"
	"github.com/Mayakarsa-id/serp/internal/brave"
	"github.com/Mayakarsa-id/serp/internal/ddg"
	"github.com/Mayakarsa-id/serp/internal/yahoo"
	"github.com/Mayakarsa-id/serp/internal/serp"
)

//go:embed web/*
var templateFS embed.FS
var tmpl = template.Must(
	template.New("").Funcs(template.FuncMap{
		"html": func(content string) template.HTML {
			return template.HTML(content)
		},
	}).ParseFS(templateFS, "web/*.html","web/*/*.html"),
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ref := r.Referer()
		query := r.URL.Query()
		engine := strings.ToLower(query.Get("engine"))
		q := query.Get("q")
		offset := query.Get("offset")

		isHome := true

		if len(engine) > 0 && len(q) > 0 {
			isHome = false
		}

		if isHome {
			tmpl.ExecuteTemplate(w, "serp.html", map[string]string{
				"Keyword": "",
			})
			return
		}

		data := serp.SerpResponse{
			Engine: 	engine,
			Keyword: 	q,
			Offset: 	offset,
			Ref: 	ref,
		};

		switch engine {
			case "yahoo":
				offsetNum, err := strconv.Atoi(offset)
				if err != nil {}
				err = yahoo.Search(&data, q, int8(offsetNum))
				if err != nil {}
				tmpl.ExecuteTemplate(w, "serp.html", data)
				break;
			case "ddg":
				err := ddg.Search(&data, q, offset)
				if err != nil {}
				tmpl.ExecuteTemplate(w, "serp.html", data)
				break;
			case "brave":
				offsetNum, err := strconv.Atoi(offset)
				if err != nil {}
				err = brave.Search(&data, q, int8(offsetNum))
				if err != nil {}
				tmpl.ExecuteTemplate(w, "serp.html", data)
				break;
			default:
				tmpl.ExecuteTemplate(w, "serp.html", map[string]string{
					"Keyword": q,
				})
				break;
		}
	})

	http.ListenAndServe(":8000", nil)
}
