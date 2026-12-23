package main

import (
	"database/sql"

	"github.com/Vazul15/go-lib-restserver"
	"inventory/internal/connector/restserver/router"
)

type app struct {
	database *sql.DB
	server   restserver.IServer
	router   *router.Router
}
