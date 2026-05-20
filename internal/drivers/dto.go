package drivers

type CreateDriverRequest struct {
	VehicleNumber string `json:"vehicle_number" binding:"required"`
}

type UpdateLocationRequest struct {
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
}
