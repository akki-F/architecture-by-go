package main

import (
	"log"
	"net/http"

	"go-architecture/onion-architecture/application"
	"go-architecture/onion-architecture/infrastructure"
	"go-architecture/onion-architecture/presentation"

	"github.com/gorilla/mux"
)

func main() {
	// リポジトリの初期化（インフラストラクチャ層）
	userRepository := infrastructure.NewUserDb()

	// サービスの初期化（アプリケーション層）
	userService := application.NewUserApplicationService(userRepository)

	// コントローラーの初期化（プレゼンテーション層）
	userController := presentation.NewUserController(userService)

	// ルーターの設定
	router := mux.NewRouter()

	// ユーザー関連のルート
	router.HandleFunc("/api/users", userController.GetUser).Methods("GET")

	// サーバー起動
	port := "8082"
	log.Printf("http://localhost:%s/api/users?id=1\n", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
