package main

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ApiResponse struct {
	Count       int      `json:"count"`
	Pages       int      `json:"pages"`
	CurrentPage int      `json:"current_page"`
	Results     []Result `json:"results"`
}

type Result struct {
	Rank           int         `json:"rank"`
	Ticker         string      `json:"ticker"`
	Name           string      `json:"name"`
	Mentions       json.Number `json:"mentions"`
	Upvotes        json.Number `json:"upvotes"`
	Rank24hAgo     json.Number `json:"rank_24h_ago"`
	Mentions24hAgo json.Number `json:"mentions_24h_ago"`
}

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("templates/*")

	// Initialize Gin router
	router.GET("/", func(c *gin.Context) {
		resp, err := http.Get("https://apewisdom.io/api/v1.0/filter/all-stocks")
		if err != nil {
			c.String(http.StatusInternalServerError, "Error fetching data: %v", err)
			return
		}
		defer resp.Body.Close()

		var apiResp ApiResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			c.String(http.StatusInternalServerError, "Error decoding JSON: %v", err)
			return
		}

		c.HTML(http.StatusOK, "index.html", gin.H{
			"Count":       apiResp.Count,
			"Pages":       apiResp.Pages,
			"CurrentPage": apiResp.CurrentPage,
			"Results":     apiResp.Results,
		})
	})
	router.Run(":8080")
}
