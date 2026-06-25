# ASCII Art Web Generator

## Description

ASCII Art Web Generator is a web application built with Go that converts user text into ASCII art using different banner styles. Users enter text through a web interface, choose a font style and color, then generate styled ASCII output directly in the browser.

The application uses Go HTTP handlers and HTML templates to render pages and process form submissions.

Features:

- Generate ASCII art from user input
- Multiple banner styles
- Color selection
- Persistent form values after submission
- Error handling with proper HTTP status codes
- Simple and responsive interface

---

### Requirements

- Go 1.22 or higher

### Run the application

go run .

Server starts on:

http://localhost:8081

Open the URL in your browser.
Project Structure

ascii-art-web/
│
├── main.go
├── asciiProcessor.go
├── ascii-art-web.html
├── standard.txt
├── shadow.txt
├── thinkertoy.txt
├── go.mod
└── README.md


| File                 | Description                                |
| -------------------- | ------------------------------------------ |
| `main.go`            | Starts the HTTP server and handles routing |
| `asciiProcessor.go`  | Contains ASCII art generation logic        |
| `ascii-art-web.html` | Frontend HTML template                     |
| `standard.txt`       | Standard ASCII banner                      |
| `shadow.txt`         | Shadow ASCII banner                        |
| `thinkertoy.txt`     | Thinkertoy ASCII banner                    |
| `go.mod`             | Go module configuration                    |
| `README.md`          | Project documentation                      |

---

## Implementation Details

### HTTP Routing

The application uses Go standard library routing.

```go
http.HandleFunc("GET /", homeHandler)
http.HandleFunc("POST /ascii-art", homeHandler)

Template Rendering

HTML pages are rendered using Go templates.

template.ParseFiles("ascii-art-web.html")

Dynamic data is injected into the template using:

ts.Execute(w, data)

Form Processing

The server processes form data from the browser using:

r.ParseForm()

User inputs include:

    ASCII text
    Banner style
    Color
    Alignment

ASCII Art Algorithm

The algorithm works as follows:

    Read the selected banner file.
    Split the banner into ASCII character blocks.
    Convert each character from user input into ASCII representation.
    Combine the ASCII rows line by line.
    Return the final ASCII art output.

Example flow:

Input Text → Character Mapping → ASCII Conversion → Render Output

Error Handling

The application returns appropriate HTTP status codes.
Status Code 	Description
200 OK 	Successful request
400 Bad Request 	Invalid form data
404 Not Found 	Missing template or banner
500 Internal Server Error 	Unhandled server error
Technologies Used

    Go
    HTML
    CSS
    Go Templates
    net/http package

Example

Input:

HELL

Output:

 _   _ _____ _     _     
| | | | ____| |   | |    
| |_| |  _| | |   | |    
|  _  | |___| |___| |___ 
|_| |_|_____|_____|_____|
