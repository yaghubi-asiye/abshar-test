package dto

type DistanceRequest struct {
	Lat1 float64 `form:"lat1" binding:"required"`
	Lng1 float64 `form:"lng1" binding:"required"`
	Lat2 float64 `form:"lat2" binding:"required"`
	Lng2 float64 `form:"lng2" binding:"required"`
}
