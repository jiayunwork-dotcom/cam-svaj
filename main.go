// cam-svaj：盘形凸轮从动件 SVAJ 运动规律核算。
//
// 入口只做接线：解析 -http 地址、把 web/ 静态目录与内置算例
// 交给 internal/web，由它注册 /api/svaj、/api/point 两个核算
// 接口并托管前端页面。所有求解逻辑都在 internal/ 下。
package main

import (
	"embed"
	"flag"
	"log"
	"net/http"

	"cam-svaj/internal/web"
)

//go:embed web
var webFS embed.FS

//go:embed example/cycloid-30.json
var cycloid30JSON []byte

func main() {
	httpAddr := flag.String("http", ":8080", "serve the web console on this address (e.g. :8080)")
	flag.Parse()

	handler := web.NewServer(web.Assets{
		WebFS: webFS,
		Examples: map[string][]byte{
			"cycloid-30": cycloid30JSON,
		},
	})

	log.Printf("cam-svaj web console on http://localhost%s", *httpAddr)
	if err := http.ListenAndServe(*httpAddr, handler); err != nil {
		log.Fatal(err)
	}
}
