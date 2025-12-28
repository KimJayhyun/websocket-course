package network

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/gin-contrib/cors"
)


type Network struct {
	engine *gin.Engine
}

func NewServer() *Network {
	n := &Network{engine: gin.New()}

	n.engine.Use(gin.Logger())
	n.engine.Use(gin.Recovery())
	n.engine.Use(cors.New(cors.Config{
		AllowWebSockets: true,
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT"},
		AllowHeaders: []string{"*"},
		AllowCredentials: true,
	}))





	return n
}

func (n *Network) StartServer() error {
	log.Println("Starting Server")
	return n.engine.Run(":8080")
}