package main

import (
	"net/http"
	"rustpbx-backend/config"
	"rustpbx-backend/data"
	router "rustpbx-backend/internal/routers"
	"rustpbx-backend/pkg/log"
	"time"
)

func main() {
	log.InitLogger(config.GetConfig().Log.Path, config.GetConfig().Log.Level)
	log.Logger.Info("config", log.Any("config", config.GetConfig()))

	log.Logger.Info("init db", log.Any("db", config.GetConfig().DB))
	err := data.InitDB(config.GetConfig().DB.Path)
	if err != nil {
		log.Logger.Error("init db error", log.Any("dbError", err))
		return
	}

	log.Logger.Info("start ws_server", log.String("start", "start web sever..."))

	newRouter := router.NewRouter()
	port := config.GetConfig().Port

	s := &http.Server{
		Addr:           ":" + port,
		Handler:        newRouter,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	err = s.ListenAndServe()

	if nil != err {
		log.Logger.Error("ws_server error", log.Any("serverError", err))
	}

}
