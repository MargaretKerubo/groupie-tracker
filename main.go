package main

import(
	"fmt"
	"image"
)

type artists struct{
	ID int
	Name string
	Image image.image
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

type relation struct{
	ID int
	Dateslocation map[string][]string
}

var tmpl *template.Template

func main(){
	tmpl 
}