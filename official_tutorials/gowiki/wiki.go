package main

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"regexp"
)

// 定义数据结构
type Page struct {
	Title string
	Body  []byte
}

// 定义 save() 方法
func (p *Page) save() error {
	filename := p.Title + ".txt"
	return os.WriteFile(filename, p.Body, 0600)
}

// 加载page
func loadPage(title string) *Page {
	filename := title + ".txt"
	body, _ := os.ReadFile(filename)
	return &Page{Title: title, Body: body}
}

// 加载page version2
func loadPage2(title string) (*Page, error) {
	filename := title + ".txt"
	body, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	return &Page{Title: title, Body: body}, nil
}

// 查看
func viewHandler(w http.ResponseWriter, r *http.Request, title string) {
	// title := r.URL.Path[len("/view/"):]

	// title, err := getTitle(w, r)
	// if err != nil {
	// return
	// }

	p, err := loadPage2(title)
	// fmt.Fprintf(w, "<h1>%s<h1><div>%s</div>", p.Title, p.Body)

	// t, _ := template.ParseFiles("view.html")
	// t.Execute(w, p)

	if err != nil {
		http.Redirect(w, r, "/edit/"+title, http.StatusNotFound)
	}

	renderTemplate(w, "view", p)
}

// 编辑
func editHandler(w http.ResponseWriter, r *http.Request, title string) {
	// title := r.URL.Path[len("/edit/"):]

	// title, err := getTitle(w, r)
	// if err != nil {
	// return
	// }

	p, err := loadPage2(title)
	if err != nil {
		p = &Page{Title: title}
	}

	// 硬编码
	// fmt.Fprintf(w, "<h1>Editing %s</h1>"+
	// 	"<form action=\"/save/%s\" method=\"POST\">"+
	// 	"<textarea name=\"body\">%s</textarea><br>"+
	// 	"<input type=\"submit\" value=\"Save\">"+
	// 	"</form>",
	// 	p.Title, p.Title, p.Body)

	// 渲染模板
	// t, _ := template.ParseFiles("edit.html")
	// t.Execute(w, p)

	renderTemplate(w, "edit", p)
}

// 模板缓存
var templates = template.Must(template.ParseFiles("edit.html", "view.html"))

// 重构: 渲染模板
func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
	// t, _ := template.ParseFiles(tmpl + ".html")
	// t.Execute(w, p)

	// 错误处理
	// t, err := template.ParseFiles(tmpl + ".html")
	// if err != nil {
	// http.Error(w, err.Error(), http.StatusInternalServerError)
	// return
	// }
	// err = t.Execute(w, p)
	// if err != nil {
	// http.Error(w, err.Error(), http.StatusInternalServerError)
	// }

	// 改用模板缓存
	err := templates.ExecuteTemplate(w, tmpl+".html", p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// 保存
func saveHandler(w http.ResponseWriter, r *http.Request, title string) {
	// title := r.URL.Path[len("/save/"):]

	// title, err := getTitle(w, r)
	// if err != nil {
	// return
	// }
	body := r.FormValue("body")
	p := &Page{Title: title, Body: []byte(body)}

	err := p.save()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	http.Redirect(w, r, "/view/"+title, http.StatusFound)
}

// 正则匹配: 验证请求路径
var validPath = regexp.MustCompile("^/(edit|save|view)/([a-zA-Z0-9]+)$")

// 使用正则匹配 title
func getTitle(w http.ResponseWriter, r *http.Request) (string, error) {
	m := validPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		http.NotFound(w, r)
		return "", errors.New("invalid Page title")
	}
	return m[2], nil
}

// 函数字面量 和 闭包
// func viewHandler(w http.ResponseWriter, r *http.Request, title string)
// func editHandler(w http.ResponseWriter, r *http.Request, title string)
// func saveHandler(w http.ResponseWriter, r *http.Request, title string)

// 这里的参数fn是一个函数类型
func makeHandler(fn func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 解析title
		m := validPath.FindStringSubmatch(r.URL.Path)
		if m == nil {
			http.NotFound(w, r)
			return
		}
		// 调用 fn
		fn(w, r, m[2])
	}
}

func main() {
	p1 := &Page{Title: "测试标题", Body: []byte("这是一个测试body")}
	p1.save()
	p2, _ := loadPage2("测试标题")
	fmt.Println(string(p2.Body))

	// http.HandleFunc("/view/", viewHandler)
	// http.HandleFunc("/edit/", editHandler)
	// http.HandleFunc("/save/", saveHandler)

	http.HandleFunc("/view/", makeHandler(viewHandler))
	http.HandleFunc("/edit/", makeHandler(editHandler))
	http.HandleFunc("/save/", makeHandler(saveHandler))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
