package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func f1(w http.ResponseWriter, r *http.Request) {
	//定义一个函数
	//要么只有一个返回值，要么两个返回值，第二个返回值必须要是error类型

	k := func(name string) (string, error) {
		return name + "马年超旺", nil

	}
	//定义模板
	//解析模板
	t := template.New("f.html")
	t.Funcs(template.FuncMap{
		"kua99": k,
	})
	_, err := t.ParseFiles("./wed3/f.html")
	//t, err := template.New("f.html").ParseFiles("./wed3/f.html")
	//创建一个名字是f的模板对象，名字一定要与模板的名字能对应上
	if err != nil {
		fmt.Printf("parse templare failed,err:%v\n", err)
		return
	}
	//渲染模板
	name := "奉卿楠"
	t.Execute(w, name)
}

func main() {
	http.HandleFunc("/", f1)
	err := http.ListenAndServe(":9000", nil)
	if err != nil {
		fmt.Println("Http serve start failed,err:%v", err)
		return
	}
}
