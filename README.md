# Go GraphQL POC

This is a proof-of-concept (POC) project demonstrating a GraphQL API built with Go, using [gqlgen](https://github.com/99designs/gqlgen) and [Gin](https://github.com/gin-gonic/gin). The API connects to a PostgreSQL database and exposes movie-related data.

## Features

- GraphQL API with [gqlgen]
- RESTful endpoints with Gin (optional)
- PostgreSQL integration
- Auto-generated models and resolvers
- GraphQL Playground for interactive queries

## Project Structure

- `main.go` — Application entrypoint, sets up Gin and GraphQL server
- `database/` — Database connection logic
- `graph/` — GraphQL schema, resolvers, and generated code
- `models/` — Data models
- `handlers/` — HTTP handlers (if any)
- `routes/` — Route definitions
- `cmd/seeder/` — Database seeder utility

## Getting Started

### Prerequisites

- Go 1.18+
- PostgreSQL

### Setup

1. Clone the repository:# golang-graphql-poc
Go graphql playground
   ```git clone https://github.com/tyanakiev/golang-graphql-poc.git cd golang-graphql-poc```
2. Install dependencies:
   ```go mod download```
3. Set up PostgreSQL database and update the connection string in `database/connection.go`.
4. Run database migrations (if applicable).
5. (Optional) Seed the database with initial data:
   ```go run cmd/seeder/main.go```
6. Start the server:
   ```go run main.go```
7. Access the GraphQL Playground at [http://localhost:8080/playground](http://localhost:8080/playground)

## Example Query

```graphql
query {
  movies {
    id
    title
    year
  }
}