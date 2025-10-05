package routes

import (
	"go-poc/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterMovieRoutes(r *gin.Engine) {
	r.GET("/movies", handlers.GetMovies)
	r.GET("/movies/:id", handlers.GetMovieByID)
}
