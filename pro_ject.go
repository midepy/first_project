package main

import (
	"example.com/pro_ject/api_test/db"
	"example.com/pro_ject/routes"

	"github.com/gin-gonic/gin"
)
func main() {
	db.InitDB()
	server := gin.Default()
    
   routes.RegisterRoutes(server)
	
	server.Run(":8080")
	 
}

