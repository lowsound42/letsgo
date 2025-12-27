package models

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	DB "github.com/jackc/pgx/v5/pgxpool"

	"time"
)

type Snippet struct {
	ID      int
	Title   string
	Content string
	Created time.Time
	Expires time.Time
}

// Define a SnippetModel type which wraps a sql.DB connection pool.
type SnippetModel struct {
	DB *DB.Pool
}

// This will insert a new snippet into the database.
func (m *SnippetModel) Insert(ctx context.Context, title string, content string, expires int) (int, error) {
	stmt := `INSERT INTO snippets (title, content, created, expires)
    VALUES($1, $2, (NOW() AT TIME ZONE 'UTC'), (NOW() AT TIME ZONE 'UTC') + $3 * INTERVAL '1 day')
    RETURNING id`

	var id int
	err := m.DB.QueryRow(ctx, stmt, title, content, expires).Scan(&id)
	fmt.Println(id)
	if err != nil {
		return 0, err
	}
	fmt.Println("SUCCESS")
	return id, nil
}

// This will return a specific snippet based on its id.
func (m *SnippetModel) Get(id int, ctx context.Context) (Snippet, error) {
	stmt := `select * from snippets where id = $1;`
	var s Snippet
	err := m.DB.QueryRow(ctx, stmt, id).Scan(&s.ID, &s.Title, &s.Content, &s.Created, &s.Expires)
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return Snippet{}, ErrNoRecord
		} else {
			return Snippet{}, err
		}
	}
	return s, nil
}

func (m *SnippetModel) Latest(ctx context.Context) ([]Snippet, error) {
	stmt := `SELECT id, title, content, created, expires
    FROM snippets
    WHERE expires > (NOW() AT TIME ZONE 'UTC')
    ORDER BY created DESC
    LIMIT 10`

	rows, err := m.DB.Query(ctx, stmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	snippets := []Snippet{}

	for rows.Next() {
		s := &Snippet{}
		err = rows.Scan(&s.ID, &s.Title, &s.Content, &s.Created, &s.Expires)
		if err != nil {
			return nil, err
		}
		snippets = append(snippets, *s)
	}

	// Check for errors after iteration
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return snippets, nil
}
