package main

import(
	"fmt"
	"image"
	"log"
	"net/http"
	"html/template"
	"encoding/json"
	"io/ioutil"
)

type artists struct{
	ID int
	Name string
	Image string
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
var allArtists []arstists

func main(){
	var err error
	tmpl, err = template.ParseFiles("templates/*.html")
	if err != nil{
		log.Fatal("Error opening template: ", err)
	}

	allArtists, err = fetchArtistsFromAPI()
	if err != nil{
		log.Fatal("Error fetching artists: ", err)
	}
	fmt.Printf("Successfully fetched %d artists\n", len(allArtists))

	http.HandleFunc("/", Homehandler)

	fmt.Println("Starting server on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func Homehandler(w http.ResponseWriter, r *http.Request){
	if r.URL.Path != "/"{
		http.NotFound(w, r)
		return
	}

	data := struct{
		Artists []artists
		Count int
	}{
		Artists: allArtists,
		count: len(allArtists)
	}

	err := tmpl.ExecuteTemplate(w, "index.html", data)
	if err != nil{
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}

func fetchArtistsFromAPI() ([]artists, error) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return nil, fmt.Errorf("failed to connect to API: %v", err)
	}
	defer resp.Body.Close(), err := http.Get("https://groupietrackers.herokuapp.com/api/artists")e()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status: %s", resp.Status)
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read API response: %v", err)
	}
	var artistsList []artists
	err = json.Unmarshal(body, &artistsList)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %v", err)
	}

	return artistsList, nil
}