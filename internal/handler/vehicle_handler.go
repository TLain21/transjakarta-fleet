package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"transjakarta_fleet/internal/model"
	"transjakarta_fleet/internal/service"
)

// VehicleHandler exposes REST endpoints for querying vehicle locations.
type VehicleHandler struct {
	locSvc *service.LocationService
}

// NewVehicleHandler creates a handler backed by the given location service.
func NewVehicleHandler(locSvc *service.LocationService) *VehicleHandler {
	return &VehicleHandler{locSvc: locSvc}
}

// RegisterRoutes wires the handler's endpoints into the Gin router.
func (h *VehicleHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/vehicles/:vehicle_id/location", h.GetLatestLocation)
	r.GET("/vehicles/:vehicle_id/history", h.GetLocationHistory)
}

// GetLatestLocation returns the most recent location for a vehicle.
//
//	GET /vehicles/:vehicle_id/location
func (h *VehicleHandler) GetLatestLocation(c *gin.Context) {
	vehicleID := c.Param("vehicle_id")

	loc, err := h.locSvc.GetLatestLocation(c.Request.Context(), vehicleID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "vehicle not found or no location data available",
		})
		return
	}

	c.JSON(http.StatusOK, loc)
}

// GetLocationHistory returns all locations for a vehicle within a time range.
//
//	GET /vehicles/:vehicle_id/history?start=<unix>&end=<unix>
func (h *VehicleHandler) GetLocationHistory(c *gin.Context) {
	vehicleID := c.Param("vehicle_id")

	startStr := c.Query("start")
	endStr := c.Query("end")

	if startStr == "" || endStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "start and end query parameters are required",
		})
		return
	}

	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start timestamp"})
		return
	}

	end, err := strconv.ParseInt(endStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end timestamp"})
		return
	}

	locations, err := h.locSvc.GetLocationHistory(c.Request.Context(), vehicleID, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch history"})
		return
	}

	// Always return an array, never null.
	if locations == nil {
		locations = []model.VehicleLocation{}
	}

	c.JSON(http.StatusOK, locations)
}
