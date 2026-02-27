package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"ordent/handler"
	"ordent/middleware"
	"ordent/models"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	secret := []byte(os.Getenv("JWT_SECRET"))

	db, err := models.OpenMySQLFromEnv()
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	appModels := models.New(db)

	getBooksHandler := handler.GetBooksHandler(appModels.Books)

	addBooksHandler := handler.CreateBooksHandler(appModels.Books)

	getMyBorrowingsHandler := handler.GetMyBorrowingsHandler(appModels.Borrowings)

	addBorrowingHandler := handler.AddBorrowingHandler(appModels.Borrowings, appModels.Books)

	returnBorrowingHandler := handler.ReturnBorrowingHandler(appModels.Borrowings, appModels.Books)

	docsHandler := handler.DocsHandler()

	http.Handle("/books", getBooksHandler)

	http.Handle("/addBooks", middleware.JWTAuth(secret)(addBooksHandler))

	http.Handle("/myBorrowings", middleware.JWTAuth(secret)(getMyBorrowingsHandler))

	http.Handle("/borrowingBook", middleware.JWTAuth(secret)(addBorrowingHandler))

	http.Handle("/returnBook", middleware.JWTAuth(secret)(returnBorrowingHandler))

	http.Handle("/login", handler.LoginHandler(appModels.Users, secret))

	http.Handle("/docs", docsHandler)

	fmt.Println("Server is running on http://localhost:" + os.Getenv("APP_PORT"))
	log.Fatal(http.ListenAndServe(":"+os.Getenv("APP_PORT"), nil))
}
