# Groupie Tracker








Groupie Tracker is a web application built with `Go (Golang)` that allows users to explore information about music artists and bands. The application consumes data from the `Groupie Tracker API` and presents it through a clean and structured web interface.

Users can browse artists, view detailed artist profiles, and navigate the application through reusable template components.

This project demonstrates backend web development with Go, template rendering, API data handling, and frontend structuring using HTML and CSS.

## Features

- Browse a list of artists and bands

- Artist cards displayed on the homepage

- Individual artist detail pages

- Reusable template layout using base.html

- Custom 404 and 500 error pages

- Responsive styling with CSS

- Server-side rendering using Go templates

- Unit testing for backend functionality

## Technologies Used

- **Go (Golang)** – backend server and routing

- **HTML Templates** – dynamic content rendering

- **CSS** – frontend styling

- **Groupie Tracker API** – external data source

- **Git** – version control

## Project Structure
```
groupie-tracker
│
├── static
│   └── css
│       └── style.css
│
├── templates
│   ├── base.html
│   ├── index.html
│   ├── artist.html
│   ├── 404.html
│   └── 500.html
│
├── go.mod
├── main.go
├── main_test.go
│
└── README.md
```
## Installation & Setup
### 1. Clone the Repository
```
git clone https://learn.zone01kisumu.ke/git/aabrown/groupie-tracker
cd groupie-tracker
```
### 2. Install Go

Ensure Go is installed on your machine.
```
go version
```
If Go is not installed, download it from:
```
https://go.dev/dl/
```
### 3. Run the Application
```
go run main.go
```
The server will start locally.

### 4. Open in Browser

Visit:
```
http://localhost:8080
```
## Screenshots
### Homepage

Displays artist cards with images and links to their profiles.

<img width="1200" alt="homepage screenshot" src="screenshots/homepage.png">

### Artist Details Page

Shows detailed information about a selected artist.

<img width="1200" alt="artist page screenshot" src="screenshots/artist.png">

Error Page Example

Custom error handling improves user experience.

<img width="1200" alt="404 page screenshot" src="screenshots/404.png">

## Application Pages
### Homepage

Displays a list of artists retrieved from the API. Each artist card includes:

- Artist image

- Artist name

- Link to view more details

### Artist Details Page

Displays more information about a selected artist including:

- Artist image

- Creation date

- First album release

- Band members

- Related information from the API

### Error Pages

Custom error handling is implemented for:

- 404 – Page Not Found

- 500 – Internal Server Error

## Running Tests

This project includes tests written using Go's built-in testing framework.

Run tests with:
```
go test ./...
```
## Learning Objectives

This project demonstrates:

- Building a web server using Go

- Consuming external APIs

- Using Go HTML templates

- Structuring web projects

- Implementing custom error handling

- Writing backend tests

- Using Git for collaboration

## Future Improvements

- Search and filter artists

- Artist location mapping

- Improved UI responsiveness

- Pagination for large datasets

- Enhanced testing coverage

## Contributors
1. Aaron Brown
2. Margaret Kerubo
3. Charity Ochieng

## License

This project is open source and available under the MIT License.