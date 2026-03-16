package main

import(
	"fmt"
	"log"
	"net/http"
	"html/template"
	"encoding/json"
	"io/ioutil"
	"strconv"
	"strings"
)

type artists struct{
	ID int
	Name string
	Image string
	CreationDate int
	FirstAlbum string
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
	ID int `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

var tmpl *template.Template
var allArtists []artists

func main(){
	var err error
	tmpl, err = template.ParseGlob("templates/*.html")
	if err != nil{
		log.Fatal("Error opening template: ", err)
	}

	allArtists, err = fetchArtistsFromAPI()
	if err != nil{
		log.Fatal("Error fetching artists: ", err)
	}
	fmt.Printf("Successfully fetched %d artists\n", len(allArtists))

	http.HandleFunc("/", Homehandler)
	http.HandleFunc("/artist/", ArtistHandler)

	// Serve static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	fmt.Println("Starting server on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func Homehandler(w http.ResponseWriter, r *http.Request){
	if r.URL.Path != "/"{
		NotFoundHandler(w, r)
		return
	}

	data := struct{
		Artists []artists
		Count int
	}{
		Artists: allArtists,
		Count: len(allArtists),
	}

	err := tmpl.ExecuteTemplate(w, "base", data)
	if err != nil{
		ServerErrorHandler(w, r)
		return
	}
}

func fetchArtistsFromAPI() ([]artists, error) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return nil, fmt.Errorf("failed to connect to API: %v", err)
	}
	defer resp.Body.Close()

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

func ArtistHandler(w http.ResponseWriter, r *http.Request){
	idStr := strings.TrimPrefix(r.URL.Path, "/artist/")
	id, err := strconv.Atoi(idStr)
	if err != nil{
		NotFoundHandler(w, r)
		return
	}

	if id < 1 || id > len(allArtists) {
		NotFoundHandler(w, r)
		return
	}

	artist := allArtists[id-1]

	locations, err := fetchArtistLocations(id)
	if err != nil {
        fmt.Printf("Warning: Could not fetch locations: %v\n", err)
        locations = []string{}
    }

	dates, err := fetchArtistDates(id)
	if err != nil {
		fmt.Printf("Warning: Could not fetch dates: %v\n", err)
		dates = []string{}
	}

	relations, err := fetchArtistRelations(id)
	if err != nil{
		fmt.Printf("Could not fetch relations: %v\n", err)
		relations = make(map[string][]string)
	}

	data := struct {
        Artist    artists
        Locations []string
		Dates     []string
		Relations map[string][]string
    }{
        Artist:    artist,
        Locations: locations,
		Dates:     dates,
		Relations:	relations,
    }

	tmpl, err := template.ParseFiles(
        "templates/base.html",
        "templates/artist.html",
    )

	if err != nil {
		ServerErrorHandler(w, r)
		return
	}

	tmpl.ExecuteTemplate(w, "base", data)
}

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusNotFound)

    tmpl, err := template.ParseFiles(
        "templates/base.html",
        "templates/404.html",
    )

    if err != nil {
        ServerErrorHandler(w, r)
		return
    }

    tmpl.ExecuteTemplate(w, "base", nil)
}

func ServerErrorHandler(w http.ResponseWriter, r *http.Request) {
    tmpl, err := template.ParseFiles(
        "templates/base.html",
        "templates/500.html",
    )
    if err != nil {
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusInternalServerError)

    err = tmpl.ExecuteTemplate(w, "base", nil)
    if err != nil {
       return
    }
}

func fetchArtistLocations(artistID int) ([]string, error) {
    url := fmt.Sprintf("https://groupietrackers.herokuapp.com/api/locations/%d", artistID)
    resp, err := http.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to locations API: %v", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("locations API returned status: %s", resp.Status)
    }

    body, err := ioutil.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read locations response: %v", err)
    }
    
    var locationData struct {
        Locations []string `json:"locations"`
    }
    err = json.Unmarshal(body, &locationData)
    if err != nil {
        return nil, fmt.Errorf("failed to parse locations JSON: %v", err)
    }

    return locationData.Locations, nil
}

func fetchArtistDates(artistID int) ([]string, error) {
	url := fmt.Sprintf("https://groupietrackers.herokuapp.com/api/dates/%d", artistID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to dates API: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("dates API returned status: %s", resp.Status)
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read dates response: %v", err)
	}

	var datesData struct {
		Dates []string `json:"dates"`
	}
	err = json.Unmarshal(body, &datesData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse dates JSON: %v", err)
	}

	return datesData.Dates, nil
}

func fetchArtistRelations(artistID int) (map[string][]string, error){
	url := fmt.Sprintf("https://groupietrackers.herokuapp.com/api/relation/%d", artistID)
	resp, err := http.Get(url)
	if err != nil{
		return nil, fmt.Errorf("Failed to connect to relations API: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK{
		return nil, fmt.Errorf("relations API returned status: %s", resp.Status)
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read relations response: %v", err)
	}

	var relationData relation
	err = json.Unmarshal(body, &relationData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse relations JSON: %v", err)
	}

	return relationData.DatesLocations, nil
}