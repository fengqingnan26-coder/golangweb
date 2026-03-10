package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func sayHello(w http.ResponseWriter, r *http.Request) {
	//解析模板
	t, err := template.ParseFiles("./web1/hello.tmpl.html")
	if err != nil {
		fmt.Println("Prase template failed,err:%v", err)
		return
	}
	//渲染模板
	t.Execute(w, "xnuxuwu")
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
