package sql

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func Connectpostgres(ctx context.Context) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, "postgres://postgres:787898@localhost:5432/postgres")
	if err != nil{
		return nil,err 
	}
	if err := conn.Ping(ctx); err != nil{
		return nil,err
	}
	return conn,nil
}