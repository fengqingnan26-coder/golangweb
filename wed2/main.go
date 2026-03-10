package main

import (
	"fmt"
	"html/template"
	"net/http"
)

type User struct {
	Name   string
	Gender string
	Age    int
}

func sayHello(w http.ResponseWriter, r *http.Request) {
	//解析模板
	t, err := template.ParseFiles("./wed2/hello.html")
	if err != nil {
		fmt.Println("Prase template failed,err:%v", err)
		return
	}
	//渲染模板
	u1 := User{
		Name:   "奉楠",
		Gender: "男",
		Age:    28,
	}
	m1 := map[string]interface{}{
		"name":   "奉楠",
		"age":    "18",
		"gender": "男",
	}
	hobbylist := []string{
		"养猫",
		"养狗",
		"买彩票",
	}
	t.Execute(w, map[string]interface{}{
		"u1":    u1,
		"m1":    m1,
		"hobby": hobbylist,
	})
	if err != nil {
		fmt.Println("render template failed,err:%v", err)
		return
	}

}
func main() {
	http.HandleFunc("/", sayHello)
	err := http.ListenAndServe(":9000", nil)
	if err != nil {
		fmt.Println("HTTP server start Failed,err:%v", err)
		return
	}
}
