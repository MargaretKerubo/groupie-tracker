package main

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// Initialize templates relative to the project root
	var err error
	tmpl, err = template.ParseGlob("templates/*.html")
	if err != nil {
		panic("Failed to parse templates for testing: " + err.Error())
	}

	// Initialize dummy data for testing
	allArtists = []artists{
		{
			ID:           1,
			Name:         "Queen",
			Image:        "https://groupietrackers.herokuapp.com/api/images/queen.jpeg",
			CreationDate: 1970,
			FirstAlbum:   "14-12-1973",
			Members:      []string{"Freddie Mercury", "Brian May", "John Deacon", "Roger Taylor"},
		},
	}

	// Run tests
	os.Exit(m.Run())
}

func TestHomeRouteReturns200(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(Homehandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Homehandler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
}

func TestArtistRouteReturns200(t *testing.T) {
	// Test an existing artist (ID: 1)
	req, err := http.NewRequest("GET", "/artist/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ArtistHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("ArtistHandler returned wrong status code for valid artist: got %v want %v",
			status, http.StatusOK)
	}
}

func TestInvalidRouteReturns404(t *testing.T) {
	// Test root handler for a 404 route
	req, err := http.NewRequest("GET", "/invalid-route", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(Homehandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("Homehandler returned wrong status code for invalid route: got %v want %v",
			status, http.StatusNotFound)
	}
}

func TestArtistRouteInvalidIDReturns404(t *testing.T) {
	// Test non-existent artist ID (ID: 999)
	req, err := http.NewRequest("GET", "/artist/999", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ArtistHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("ArtistHandler returned wrong status code for invalid artist ID: got %v want %v",
			status, http.StatusNotFound)
	}
}
