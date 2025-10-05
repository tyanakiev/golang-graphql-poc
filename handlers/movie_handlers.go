package handlers

import (
	"go-poc/database"
	"go-poc/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// / GetMovies godoc
// @Summary Get all movies
// @Description List movies with optional pagination
// @Tags movies
// @Produce json
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} map[string]interface{}
// @Router /movies [get]
func GetMovies(c *gin.Context) {
	start := time.Now()

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "500"))
	offset := (page - 1) * limit

	// Step 1: Fetch movies only
	var movies []models.Movie
	if err := database.DB.Select("id", "title", "year", "genre").
		Limit(limit).Offset(offset).Find(&movies).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	movieIDs := make([]string, len(movies))
	movieMap := make(map[string]*models.Movie)
	for i := range movies {
		movieIDs[i] = movies[i].ID
		movies[i].Reviews = []models.Review{}
		movies[i].Actors = []models.Actor{}
		movieMap[movies[i].ID] = &movies[i]
	}

	// Step 2: Batch load reviews
	var reviews []models.Review
	if len(movieIDs) > 0 {
		if err := database.DB.Where("movie_id IN ?", movieIDs).Find(&reviews).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		for _, r := range reviews {
			if m, ok := movieMap[r.MovieID]; ok {
				m.Reviews = append(m.Reviews, r)
			}
		}
	}

	// Step 3: Batch load movie-actor associations
	var movieActors []models.MovieActor
	if len(movieIDs) > 0 {
		if err := database.DB.Where("movie_id IN ?", movieIDs).Find(&movieActors).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	// Step 4: Batch load actors
	actorIDsMap := make(map[string]struct{})
	for _, ma := range movieActors {
		actorIDsMap[ma.ActorID] = struct{}{}
	}
	actorIDs := make([]string, 0, len(actorIDsMap))
	for id := range actorIDsMap {
		actorIDs = append(actorIDs, id)
	}

	var actors []models.Actor
	if len(actorIDs) > 0 {
		if err := database.DB.Where("id IN ?", actorIDs).Find(&actors).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	actorMap := make(map[string]models.Actor)
	for _, a := range actors {
		actorMap[a.ID] = a
	}
	for _, ma := range movieActors {
		if m, ok := movieMap[ma.MovieID]; ok {
			if a, ok := actorMap[ma.ActorID]; ok {
				m.Actors = append(m.Actors, a)
			}
		}
	}

	duration := time.Since(start)

	c.JSON(http.StatusOK, gin.H{
		"records_returned": len(movies),
		"execution_time":   duration.String(),
		"data":             movies,
	})
}

// GetMovieByID godoc
// @Summary Get a movie by ID
// @Description Retrieve movie details with reviews and actors
// @Tags movies
// @Produce json
// @Param id path string true "Movie ID"
// @Success 200 {object} models.Movie
// @Failure 404 {object} map[string]string
// @Router /movies/{id} [get]
func GetMovieByID(c *gin.Context) {
	id := c.Param("id")
	var movie models.Movie
	if err := database.DB.Preload("Reviews").Preload("Actors").First(&movie, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
		return
	}
	c.JSON(http.StatusOK, movie)
}
