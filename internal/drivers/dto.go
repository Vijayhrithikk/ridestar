package drivers

type CreateDriverRequest struct {
	VehicleNumber string `json:"vehicle_number" binding:"required"`
}
