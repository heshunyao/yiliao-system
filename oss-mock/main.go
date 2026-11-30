package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// 本地模拟对象存储（OSS）：把本地目录当成 bucket 以 HTTP 静态资源方式对外提供。
// 直播录播文件写入该目录后，即可通过 http://127.0.0.1:9000/recordings/xxx.mp4 访问。
func main() {
	addr := flag.String("addr", ":9000", "监听地址")
	dir := flag.String("dir", "../deploy/oss/bucket", "存储根目录（模拟 bucket）")
	flag.Parse()

	root, err := filepath.Abs(*dir)
	if err != nil {
		log.Fatalf("解析存储目录失败: %v", err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		log.Fatalf("创建存储目录失败: %v", err)
	}

	fileServer := http.FileServer(http.Dir(root))
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// 模拟 OSS 公共读，并允许跨域拉取视频
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-cache")
		fileServer.ServeHTTP(w, r)
	})

	server := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("本地模拟 OSS 已启动: http://127.0.0.1%s 存储目录: %s", *addr, root)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
