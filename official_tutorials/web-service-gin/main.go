package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var albums = []album{
	{ID: "1", Title: "丁香花", Artist: "JayZhou", Price: 99.9},
	{ID: "2", Title: "江南", Artist: "LinJJ", Price: 39.9},
	{ID: "3", Title: "花海", Artist: "JayZhou", Price: 19.9},
}

// 查询所有
func getAlbunms(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// 添加一个
func postAlbums(c *gin.Context) {
	var newAlbum album
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusOK, newAlbum)
}

// 根据ID查询
func getAlbunmById(c *gin.Context) {
	id := c.Param("id")
	for _, a := range albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not foud"})
}

func main() {
	router := gin.Default()

	// request mapping
	router.GET("/albums", getAlbunms)
	router.POST("/albums", postAlbums)
	router.GET("/albums/:id", getAlbunmById)

	// 启动服务
	router.Run("localhost:8080")
}
