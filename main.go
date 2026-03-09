package main

import(
	"fmt"
	"image"
	"log"
	"net/http"
	"html/template"
)

type artists struct{
	ID int
	Name string
	Image image.Image
	Yearbegan string
	Do1stAlbum string
	Members []string
	Locations string
	Relations string
}

type locations struct{
	ID int
	Locations  []string
	Date string
}

type dates struct{
	ID int
	Dates []string
}

type relation struct{
	ID int
	Dateslocation map[string][]string
}

var tmpl *template.Template

func main(){
	var err error
	tmpl, err = template.ParseFiles("templates/*.html")
	if err != nil{
		log.Fatal("Error opening template: ", err)
	}

	http.HandleFunc("/", Homehandler)

	fmt.Println("Starting server on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func Homehandler(w http.ResponseWriter, r *http.Request){
	if r.URL.Path != "/"{
		http.NotFound(w, r)
		return
	}

	err := tmpl.ExecuteTemplate(w, "index.html", nil)
	if err != nil{
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}