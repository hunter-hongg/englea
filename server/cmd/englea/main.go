package main

import (
	"flag"
	"log"
	"os"

	"englea/internal/api"
	"englea/internal/store"
	"englea/internal/webui"

	"github.com/gin-gonic/gin"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	addr := flag.String("addr", envOr("ENGLEA_ADDR", "127.0.0.1:20808"), "监听地址")
	dbPath := flag.String("db", envOr("ENGLEA_DB", "./data/englea.db"), "SQLite 数据库文件路径")
	flag.Parse()

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer st.Close()

	gin.SetMode(gin.ReleaseMode)
	router := api.NewRouter(st, webui.DistFS())
	log.Printf("Englea 已启动: http://%s（数据库: %s）", *addr, *dbPath)
	if err := router.Run(*addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
