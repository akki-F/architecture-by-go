package main

import (
	"log"
	"net/http"

	"go-architecture/hexagonal-architecture/application"
	"go-architecture/hexagonal-architecture/infrastructure"
	"go-architecture/hexagonal-architecture/presentation"

	"github.com/gorilla/mux"
)

func main() {
	// リポジトリの初期化（インフラストラクチャ層）
	userRepository := infrastructure.NewUserDb()
	// ↓　依存性　インフラストラクチャがサービスに依存（依存性の逆転）
	// サービスの初期化（アプリケーション層）
	userService := application.NewUserService(userRepository)
	// ↑　依存性　プレゼンテーションがサービスに依存
	// コントローラーの初期化（プレゼンテーション層）
	userController := presentation.NewUserController(userService)

	// ルーターの設定
	router := mux.NewRouter()

	// ユーザー関連のルート
	router.HandleFunc("/api/users", userController.GetUser).Methods("GET")

	// サーバー起動
	port := "8080"
	log.Printf("http://localhost:%s/api/users?id=1\n", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
