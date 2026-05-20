package rides

type CreateRideRequest struct {
	PickupLocation string `json:"pickup_location" binding:"required"`
	DropLocation   string `json:"drop_location" binding:"required"`
}
