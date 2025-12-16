package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"golang-todo/db"
	"golang-todo/graph"
	"golang-todo/graph/generated"

	"github.com/99designs/gqlgen/graphql/handler"
)

// Setup a GraphQL server for testing
func setupServer() *handler.Server {
	err := db.Connect() // Connect to MySQL
	if err != nil {
		panic(err)
	}
	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{Resolvers: &graph.Resolver{}}))
	return srv
}

// Helper function to execute a GraphQL query/mutation
func executeQuery(t *testing.T, srv *handler.Server, query string) map[string]interface{} {
	body := map[string]string{"query": query}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/graphql", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	return resp
}

// Test creating a new Todo
func TestCreateTodo(t *testing.T) {
	srv := setupServer()

	mutation := `
    mutation {
        createTodo(title: "Test Todo") {
            id
            title
            completed
        }
    }`

	resp := executeQuery(t, srv, mutation)

	// Check if GraphQL returned errors
	if errs, ok := resp["errors"]; ok {
		t.Fatalf("GraphQL returned errors: %v", errs)
	}

	data := resp["data"].(map[string]interface{})
	todo := data["createTodo"].(map[string]interface{})

	if todo["title"] != "Test Todo" {
		t.Errorf("Expected title 'Test Todo', got %v", todo["title"])
	}

	if todo["completed"] != false {
		t.Errorf("Expected completed false, got %v", todo["completed"])
	}
}

// Test listing all Todos
func TestTodosQuery(t *testing.T) {
	srv := setupServer()

	query := `
	query {
		todos {
			id
			title
			completed
		}
	}`

	resp := executeQuery(t, srv, query)

	data := resp["data"].(map[string]interface{})
	todos := data["todos"].([]interface{})

	if len(todos) == 0 {
		t.Log("No todos yet")
	} else {
		t.Logf("Found %d todos", len(todos))
	}
}
