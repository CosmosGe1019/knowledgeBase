package main

import router "rustpbx-backend/internal/routers"

func main() {
	r := router.NewRouter()
	r.Run(":8080")
}
