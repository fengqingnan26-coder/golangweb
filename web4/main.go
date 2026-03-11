package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func index(w http.ResponseWriter, r *http.Request) {
	//定义模板
	//解析模板
	t, err := template.ParseFiles("./web4/index.html")
	if err != nil {
		fmt.Printf("parse template failed,err:%v\n", err)
		return
	}
	msg := "这是一个index继承"
	//渲染模板
	t.Execute(w, msg)

}
func home(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("./web4/home.html")
	if err != nil {
		fmt.Printf("parse template failed,err:%v\n", err)
		return
	}
	msg := "这是一个home继承"
	//渲染模板
	t.Execute(w, msg)

}
func home2(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("./web4/jicheng/home2.html", "./web4/jicheng/index2.html")
	if err != nil {
		fmt.Printf("parse template failed,err:%v\n", err)
		return
	}
	name := "夏至"
	t.ExecuteTemplate(w, "index2.html", name)
}
func index2(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("./web4/jicheng/home2.html", "./web4/jicheng/index2.html")
	if err != nil {
		fmt.Printf("parse template failed,err:%v\n", err)
		return
	}
	name := "奉楠"
	t.ExecuteTemplate(w, "home2.html", name)

}
func main() {
	http.HandleFunc("/index", index)
	http.HandleFunc("/home", home)
	http.HandleFunc("/index2", index2)
	http.HandleFunc("/home2", home2)
	err := http.ListenAndServe(":9000", nil)
	if err != nil {
		fmt.Printf("HTTP server start failed,err:%v", err)
		return
	}
}
