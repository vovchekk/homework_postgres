package main

import (
	"context"
	"fmt"
	"homeworksql/sql"
)

func main() {
	ctx := context.Background()
	_, err := sql.Connectpostgres(ctx)
	if err != nil{
		panic(err)
	}
	fmt.Println("успешное подключение к бд")
}