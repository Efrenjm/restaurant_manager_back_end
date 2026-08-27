package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

const banner = `
 ____           _                              _
|  _ \ ___  ___| |_ __ _ _   _ _ __ __ _ _ __ | |_
| |_) / _ \/ __| __/ _' | | | | '__/ _' | '_ \| __|
|  _ <  __/\__ \ || (_| | |_| | | | (_| | | | | |_
|_| \_\___||___/\__\__,_|\__,_|_|  \__,_|_| |_|\__|

 __  __
|  \/  | __ _ _ __   __ _  __ _  ___ _ __
| |\/| |/ _' | '_ \ / _' |/ _' |/ _ \ '__|
| |  | | (_| | | | | (_| | (_| |  __/ |
|_|  |_|\__,_|_| |_|\__,_|\__, |\___|_|
                          |___/
`

const version = "v1.0.0"

func main() {
	port := "8080"

	fmt.Println(banner)
	fmt.Printf(" :: Restaurant Manager ::        (%s)\n\n", version)

	router := gin.Default()

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	router.Run(":" + port)
}
