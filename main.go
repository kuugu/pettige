package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	s3Bucket := os.Getenv("USER_NAME")
	secretKey := os.Getenv("USER_NAME")

	// now do something with s3 or whatever
	fmt.Printf("%s %s\n", s3Bucket, secretKey)
}
