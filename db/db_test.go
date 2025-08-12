package db

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *sql.DB {
	// Adjust DSN: username:password@tcp(host:port)/test?parseTime=true&multiStatements=true
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "user:secret@tcp(localhost:3306)/packages?parseTime=true&multiStatements=true"
	}

	db, err := sql.Open("mysql", dsn)
	require.NoError(t, err)

	// load schema
	schema, err := os.ReadFile("../schema.sql")
	require.NoError(t, err)
	_, err = db.Exec(string(schema))
	require.NoError(t, err)

	return db
}

func TestCreateAndGetUser(t *testing.T) {
	conn := setupTestDB(t)
	defer conn.Close()

	q := New(conn) // generated constructor
	ctx := context.Background()

	// 1) Create
	_, err := q.CreateUser(ctx, CreateUserParams{
		Username: "alice",
		Email:    "alice@example.com",
	})
	require.NoError(t, err)

	// Fetch the last-inserted ID
	var lastID int64
	err = conn.QueryRow("SELECT LAST_INSERT_ID()").Scan(&lastID)
	require.NoError(t, err)

	// 2) Retrieve
	got, err := q.GetUserByID(ctx, lastID)
	require.NoError(t, err)
	require.Equal(t, lastID, got.ID)
	require.Equal(t, "alice", got.Username)
	require.Equal(t, "alice@example.com", got.Email)

	got, err = q.GetUserByID(ctx, -1)
	require.Error(t, err)
	require.True(t, errors.Is(err, sql.ErrNoRows))

	_, err = q.CreateUser(ctx, CreateUserParams{
		Username: "alice",
		Email:    "alice_bob@example.com",
	})
	require.NoError(t, err)

	users, err := q.GetUsersByUsername(ctx, "wrongusername")
	require.Nil(t, err)
	require.Nil(t, users)
}
