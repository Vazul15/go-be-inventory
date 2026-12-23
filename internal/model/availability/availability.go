package availability

type PackAvailabilityRes struct {
	PackPublicID string `json:"packPublicID"`
	Availability int64  `json:"availability"`
}

type ProductAvailabilityRes struct {
	ProductPublicID string `json:"productPublicID"`
	Availability    int64  `json:"availability"`
}
