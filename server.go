package main

import (
	"go-graphql-gorm-crud/config"
	"go-graphql-gorm-crud/graph"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-gonic/gin"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	db := config.DatabaseConnection()

	gqlServer := handler.NewDefaultServer(
		graph.NewExecutableSchema(
			graph.Config{
				Resolvers: &graph.Resolver{
					DB: db,
				},
			},
		),
	)

	r := gin.Default()

	r.POST("/query", gin.WrapH(gqlServer))

	r.GET("/", gin.WrapH(
		playground.Handler("Graphql Playground", "/query"),
	))

	r.Run()
}
