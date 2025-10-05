package main

import (
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-gonic/gin"

	"go-poc/database"
	"go-poc/graph"
	"go-poc/graph/generated"
)

func main() {
	// Connect to your DB first
	dsn := "host=localhost user=user password=newpass dbname=movies port=5432 sslmode=disable"
	if err := database.Connect(dsn); err != nil {
		log.Fatal(err)
	}

	// Get the DB instance - use database.DB directly (it's exported)
	db := database.DB

	r := gin.Default()

	// GraphQL server with DB passed to resolver
	gqlServer := handler.NewDefaultServer(
		generated.NewExecutableSchema(
			generated.Config{
				Resolvers: &graph.Resolver{
					DB: db,
				},
			},
		),
	)

	// Playground UI at /playground
	r.GET("/playground", func(c *gin.Context) {
		playground.Handler("GraphQL", "/graphql").ServeHTTP(c.Writer, c.Request)
	})

	// GraphQL endpoint at /graphql
	r.POST("/graphql", func(c *gin.Context) {
		gqlServer.ServeHTTP(c.Writer, c.Request)
	})

	// Optional: health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	log.Println("Server started at :8080")
	log.Println("GraphQL Playground: http://localhost:8080/playground")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
