package types

// game
type SetCellRequest struct {
	X *int `json:"X"`
	Y *int `json:"Y"`
}

type GetUpdatedGridRequest struct {
	X      *int `json:"X"`
	Y      *int `json:"Y"`
	Width  *int `json:"Width"`
	Height *int `json:"Height"`
}

type GetUpdatedGridResponse struct {
	Cells   []uint8 `json:"Cells"`
	Frustum Frustum `json:"Frustum"`
}

type PlayCellResponse struct {
	Success        bool   `json:"Success"`
	Message        string `json:"Message"`
	PlaysRemaining int    `json:"PlaysRemaining"`
}

// auth
type RegisterRequest struct {
	Name     *string `json:"Name"`
	Password *string `json:"Password"`
}

type LoginRequest struct {
	Name     *string `json:"Name"`
	Password *string `json:"Password"`
}

type LoginResponse struct {
	Token string `json:"Token"`
}
