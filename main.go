package main

import (
	"Url-Shortener/utils"
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"github.com/lpernett/godotenv"
)

var ctx = context.Background()

func main() {
	log.Println("Starting the server")

	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env >> file")
	}

	//define our go routes and their corresponding handler functions
	http.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		//fmt.Fprintln(w, "Welcome to the URL Shortener")
		tmpl := template.Must(template.ParseFiles("./template/index.html")) 
		tmpl.Execute(w, nil)
	})
	
	http.HandleFunc("GET /shortCode", func(writer http.ResponseWriter, req  *http.Request) {
		// Shorten the provided URL, store it and return it to our UI
		//key := utils.GetShortCode()
		shortUrl := req.URL.Query().Get("url")
		if shortUrl == "" {
			fmt.Fprintf(writer, "ShortUrl parameter is missing or empty")
			return
		}

		dbClient, err := utils.NewRedisClient()

		if err != nil {
			fmt.Println("Failed to connect to Redis")
		}

		log.Println("dbClient", dbClient)

		val, err := utils.GetLongUrl(&ctx, dbClient, shortUrl)
		if err != nil {
			fmt.Printf("error getting long url: %s", err)
			return;
		}
		fmt.Println("val", val)
		
		//fmt.Fprint(writer, "code", key)
	})
	
	http.HandleFunc("POST /shorten", func(writer http.ResponseWriter, req  *http.Request) {
		// Shorten the provided URL, store it and return it to our UI 
		url := req.FormValue("url")

		shortUrl := utils.GetShortCode()

		dbClient, err := utils.NewRedisClient()

		if(err != nil) {
			fmt.Println("Failed to connect to Redis")
		}

		key := utils.SetKeyValue(&ctx, dbClient, shortUrl, url, 0)

		longUrl, err := utils.GetLongUrl(&ctx, dbClient, key)

		if(err != nil) {
			fmt.Println("Failed to get long url")
			return;
		}

		fmt.Fprintf(writer, `<div id= "result" <p class="mt-4 text-green-600">Shortened URL: <a href="%s" class="underline"> %s </a></p> </div>`, longUrl, shortUrl)

	})

	//start the server at port 8000
	http.ListenAndServe(":8000", nil)
}