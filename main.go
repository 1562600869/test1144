package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	port := flag.Int("port", 4918, "服务端口")
	flag.Parse()

	exePath, _ := os.Executable()
	dbPath := filepath.Join(filepath.Dir(exePath), "playground.db")

	cwd, _ := os.Getwd()
	if _, err := os.Stat(filepath.Join(cwd, "playground.db")); err == nil {
		dbPath = filepath.Join(cwd, "playground.db")
	} else {
		if _, err := os.Stat("playground.db"); err == nil {
			dbPath = "playground.db"
		}
	}

	if err := InitDB(dbPath); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	mux := http.NewServeMux()
	RegisterRoutes(mux)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "index.html")
	})

	fs := http.FileServer(http.Dir("."))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("🎉 儿童乐园管理工具已启动: http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
