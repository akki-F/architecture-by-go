package main

import (
	"log"
	"net/http"

	"go-architecture/layered-architecture/application"
	"go-architecture/layered-architecture/infrastructure"
	"go-architecture/layered-architecture/presentation"

	"github.com/gorilla/mux"
)

func main() {
	// リポジトリの初期化（インフラストラクチャ層）
	userRepository := infrastructure.NewUserDb()
	// ↑　依存性　サービスがインフラストラクチャに依存
	// サービスの初期化（アプリケーション層）
	userService := application.NewUserService(userRepository)
	// ↑　依存性 プレゼンテーションがサービスに依存
	// コントローラーの初期化（プレゼンテーション層）
	userController := presentation.NewUserController(userService)

	// ルーターの設定
	router := mux.NewRouter()

	// ユーザー関連のルート
	router.HandleFunc("/api/users", userController.GetUser).Methods("GET")

	// サーバー起動
	port := "8081"
	log.Printf("http://localhost:%s/api/users?id=1\n", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
