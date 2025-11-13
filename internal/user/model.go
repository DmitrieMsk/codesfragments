package user

type User struct {
	Id   int    `json:"id"`
	Name string `name:"name"`
	Age  int    `age:"age"`
	City string `city:"city"`
}
