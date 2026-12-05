package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ListCountries returns id/name/iso for all countries.
func (a *API) ListCountries(c *gin.Context) {
	c.JSON(http.StatusOK, a.countries.List())
}

// CountriesGeoJSON returns the Leaflet-ready FeatureCollection.
func (a *API) CountriesGeoJSON(c *gin.Context) {
	c.Data(http.StatusOK, "application/geo+json", a.countries.GeoJSON())
}

// CountryNeighbors returns land-adjacent countries for the given id.
func (a *API) CountryNeighbors(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid country id"})
		return
	}

	neighbors, ok := a.countries.Neighbors(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "country not found"})
		return
	}

	c.JSON(http.StatusOK, neighbors)
}
