package main

import (
	"fmt"
	"log"
	"net/http"
	"text/template"
)

type FormData struct {
	Text, Banner, Color, Alignment, Result string
}

func main() {
	http.HandleFunc("GET /", homeHandler)
	http.HandleFunc("POST /ascii-art", homeHandler)

	log.Println("Server is running on port :http://localhost:8081")

	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		log.Fatal(err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("running")

	switch r.Method {

	case http.MethodGet:
		w.WriteHeader(http.StatusOK)

		renderTemplate(w, FormData{})
		return

	case http.MethodPost:

		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		text := r.FormValue("ascii")
		banner := r.FormValue("fontstyle")
		color := r.FormValue("color")
		alignment := r.FormValue("alignment")

		if text == "" || banner == "" {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		result := processor(text, banner)

		data := FormData{
			Text:      text,
			Banner:    banner,
			Color:     color,
			Alignment: alignment,
			Result:    result,
		}

		fmt.Println(text, banner, color, alignment)

		w.WriteHeader(http.StatusOK)

		renderTemplate(w, data)
		return

	default:
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
}

func renderTemplate(w http.ResponseWriter, data FormData) {
	ts, err := template.ParseFiles("ascii-art-web.html")
	if err != nil {
		log.Println(err)

		http.Error(w, "Template Not Found", http.StatusNotFound)
		return
	}

	err = ts.Execute(w, data)
	if err != nil {
		log.Println(err)

		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
