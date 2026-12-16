package initialize

import "testing"

func TestRemoveUnusedImports(t *testing.T) {
	src := `package main

import (
	"context"
	"fmt"
	_ "embed"

	"acme/internal/jobs"
	"acme/internal/storage"
	appsql "acme/cmd/app/sql"
	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
)

// storage.New is only in a comment.
func main() {
	jobs := newJobs()
	jobs.Run()
	fmt.Println(pgx.ErrNoRows, goose.Up)
}
`
	want := `package main

import (
	"fmt"
	_ "embed"

	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
)

// storage.New is only in a comment.
func main() {
	jobs := newJobs()
	jobs.Run()
	fmt.Println(pgx.ErrNoRows, goose.Up)
}
`
	got, err := removeUnusedImports("main.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	if _, err := removeUnusedImports("main.go", []byte("package main\nfunc {")); err == nil {
		t.Error("a file that does not parse should give an error")
	}
}
