package graph

import (
	"context"
	"fmt"
	"golang-todo/db"
	"golang-todo/graph/generated"
	"golang-todo/graph/model"

	"github.com/google/uuid"
)

/*
 * Dieser Code implementiert die Resolver-Struktur für eine GraphQL-API in Go.
 * Der Resolver dient als zentrale Struktur, über die Query- und Mutation-Resolver bereitgestellt werden.
 */
type Resolver struct{}

/*
 * Der Resolver implementiert die Methoden Mutation() und Query(), die von gqlgen verwendet werden, um die entsprechenden Resolver zu registrieren.
 */
func (r *Resolver) Mutation() generated.MutationResolver { return &mutationResolver{r} }
func (r *Resolver) Query() generated.QueryResolver       { return &queryResolver{r} }

/*
 * Die Strukturen mutationResolver und queryResolver betten den Haupt-Resolver ein.
 * Dadurch haben sie Zugriff auf gemeinsame Abhängigkeiten wie z. B. die Datenbankverbindung.
 */
type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }

/*
* Die Methode CreateTodo erstellt einen neuen Todo-Eintrag in der Datenbank.
 */
func (r *mutationResolver) CreateTodo(ctx context.Context, title string) (*model.Todo, error) {

	id := uuid.New().String()

	_, err := db.DB.Exec("INSERT INTO todos (id, title, completed) VALUES (?, ?, ?)", id, title, false)

	if err != nil {
		return nil, err
	}

	return &model.Todo{
		ID:        id,
		Title:     title,
		Completed: false,
	}, nil

}

func (r *queryResolver) Todos(ctx context.Context) ([]*model.Todo, error) {
	rows, err := db.DB.Query("SELECT id, title, completed FROM todos")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var todos []*model.Todo
	fmt.Println("print die wort ==========>", todos)

	for rows.Next() {
		var t model.Todo
		var completed int
		if err := rows.Scan(&t.ID, &t.Title, &completed); err != nil {
			return nil, err
		}
		t.Completed = completed != 0
		todos = append(todos, &t)
	}
	return todos, nil
}
func (r *mutationResolver) UpdateTodo(ctx context.Context, id string, completed bool) (bool, error) {
	_, err := db.DB.Exec("UPDATE todos SET completed=? WHERE id=?", completed, id)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *mutationResolver) DeleteTodo(ctx context.Context, id string) (bool, error) {
	_, err := db.DB.Exec("DELETE FROM todos WHERE id=?", id)
	if err != nil {
		return false, err
	}
	return true, nil
}
