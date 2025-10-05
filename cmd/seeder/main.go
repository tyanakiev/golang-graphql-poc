package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"go-poc/database"
	"go-poc/models"

	"github.com/bxcodec/faker/v3"
)

const NUM_MOVIES = 10000
const NUM_REVIEWS_PER_MOVIE = 25
const NUM_ACTORS_PER_MOVIE = 15

func main() {
	// Connect to DB
	dsn := "host=localhost user=user password=newpass dbname=movies port=5432 sslmode=disable"
	if err := database.Connect(dsn); err != nil {
		log.Fatal(err)
	}

	// AutoMigrate just in case
	if err := database.DB.AutoMigrate(&models.Movie{}, &models.Review{}, &models.Actor{}, &models.MovieActor{}); err != nil {
		log.Fatal(err)
	}

	database.DB.Migrator().DropTable(&models.MovieActor{}, &models.Review{}, &models.Actor{}, &models.Movie{})
	database.DB.AutoMigrate(&models.Movie{}, &models.Review{}, &models.Actor{}, &models.MovieActor{})

	rand.Seed(time.Now().UnixNano())
	actorsCache := map[string]*models.Actor{}

	for i := 0; i < NUM_MOVIES; i++ {
		movie := models.Movie{
			ID:    faker.UUIDHyphenated(),
			Title: faker.Sentence(),
			Year:  1980 + rand.Intn(45), // 1980-2024
			Genre: []string{"Drama", "Comedy", "Action", "Sci-Fi", "Horror"}[rand.Intn(5)],
		}

		// Reviews
		for j := 0; j < NUM_REVIEWS_PER_MOVIE; j++ {
			review := models.Review{
				ID:      faker.UUIDHyphenated(),
				User:    faker.Username(),
				Score:   rand.Intn(10) + 1,
				Comment: faker.Sentence(),
			}
			movie.Reviews = append(movie.Reviews, review)
		}

		// Actors
		for k := 0; k < NUM_ACTORS_PER_MOVIE; k++ {
			name := faker.Name()
			var actor *models.Actor
			if a, ok := actorsCache[name]; ok {
				actor = a
			} else {
				actor = &models.Actor{ID: faker.UUIDHyphenated(), Name: name}
				actorsCache[name] = actor
			}
			movie.Actors = append(movie.Actors, *actor)
		}

		// Insert movie with associations
		if err := database.DB.Create(&movie).Error; err != nil {
			fmt.Println("Error inserting movie:", err)
		}

		if (i+1)%100 == 0 {
			fmt.Println("Inserted", i+1, "movies")
		}
	}

	fmt.Println("Seeding complete!")
}
