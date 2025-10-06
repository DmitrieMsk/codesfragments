package main

import (
	"codesfragments/internal/user"
	"codesfragments/storage"
	"fmt"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	//router
	router := gin.Default()
	//router
	connStrDockerDb := "user=postgres dbname=postgres sslmode=disable host=postgres port=5432"
	// psql -U postgres -d postgres
	//
	// CREATE TABLE test_table3 (id SERIAL PRIMARY KEY, name CHARACTER(30), age int, city CHARACTER(30));
	// insert into test_table3 (name, age, city) values ('dmitry', 22, 'moskow');
	//connStr := "user=dmitriemoskvin password=0000 dbname=codesfragments sslmode=disable"
	fmt.Println("Попытка подключения к базе данных с параметрами:", connStrDockerDb)
	db, err := storage.NewDBConnect(connStrDockerDb)
	if err != nil {
		fmt.Printf("ошибка подключения к базе данных: %v\n", err)
		panic("ошибка подключения к базе данных")
	}
	fmt.Println("Успешное подключение к базе данных!")
	userRepos := user.NewUserRepository(db)
	user.NewUserHadnler(router, userRepos)

	// sqlRes, err := db.Exec("insert into test_table2 (name, age, city) values ("DIMA", $1, $2)", "22", "moskow_city")
	// if err != nil {
	// 	fmt.Println("ошибка exec: ", err)
	// }

	//id, _ := sqlRes.LastInsertId()
	fmt.Println(db)

	router.Run() // по умолчанию слушает 0.0.0.0:8080

}
