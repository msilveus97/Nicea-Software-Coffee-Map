package geospatial

import (
	"coffee-map-rest-api/helpers"
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type CoffeeRegion struct {
	CountryName      string `db:"country_name"`
	RegionName       string `db:"region_name"`
	RegionGeometries string `db:"region_geometries"`
}

type CoffeeRegionsResponse struct {
	CoffeeRegions []CoffeeRegion
}

func GetAllGeoJsonControler(c *gin.Context) {
	// Auth Check

	coffeeRegions := getAllGeoJsonService()

	coffeRegionsResponse := CoffeeRegionsResponse{
		CoffeeRegions: coffeeRegions,
	}

	c.JSON(http.StatusOK, coffeRegionsResponse)

}

func getAllGeoJsonService() []CoffeeRegion {
	pool, err := helpers.ConnectToDatabase()

	queryResults, err := pool.Query(context.Background(), "SELECT country_name, region_name, ST_AsGeoJSON(region_geometries) AS region_geometries FROM coffee_regions")

	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
	}

	coffeeRegions, err := pgx.CollectRows(queryResults, pgx.RowToStructByName[CoffeeRegion])

	fmt.Sprintf("%v", coffeeRegions)

	if err != nil {
		fmt.Fprintf(os.Stderr, err.Error())
	}

	return coffeeRegions
}
