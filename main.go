package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginPin struct {
	PropertyId string `json:"propertyId"`
	PlayerId   string `json:"playerId"`
	Message    string `json:"message"`
}

func main() {
	r := gin.Default()
	connStr := "dbname=ddqgrodp12e1h3 user=uf2frkt5pg928k password=pf8511ec29bdd2878b0811a6cab00b3c6d47459eaada9196919341d121a87552b host=c9n6qtf5jru089.cluster-czrs8kj4isg7.us-east-1.rds.amazonaws.com sslmode-require"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	r.POST("/players/:userid/pin/validate", func(c *gin.Context) {
		id := c.Param("userid")
		bodyAsByteArray, _ := ioutil.ReadAll(c.Request.Body)
		jsonmap := make(map[string]interface{})
		json.Unmarshal(bodyAsByteArray, &jsonmap)
		var pin string
		if data, ok := jsonmap["data"].(map[string]interface{}); ok {
			pin = data["pinNumber"].(string)

		}
		fmt.Println(pin)
		QueryStatement := "Select pin from players Where playerid='" + id + "'"
		var pindb string
		rows, err := db.Query(QueryStatement)
		defer rows.Close()
		fmt.Println(err)
		for rows.Next() {
			if err := rows.Scan(&pindb); err != nil {
				log.Fatal(err)
			}
		}
		if err := rows.Err(); err != nil {
			panic(err.Error())
		}
		if pindb == pin {
			dataToSend := LoginPin{
				PropertyId: "MIE",
				PlayerId:   id,
				Message:    "Player Pin validation Successful",
			}
			c.JSON(http.StatusOK, dataToSend)
		} else {
			customStatusCode := 2001
			c.JSON(http.StatusForbidden, gin.H{
				"code":    customStatusCode,
				"message": "Login Failed",
			})
		}
	})
	r.Run()
}
