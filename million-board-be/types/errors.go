package types

import "errors"

// --- Auth Errors ---
var (
	ErrPasswordMismatch      = errors.New("password hash mismatch")
	ErrInvalidTokenFormat    = errors.New("invalid token format")
	ErrInvalidTokenSignature = errors.New("invalid token signature")
	ErrTokenDecodeFailed     = errors.New("failed to decode token")
	ErrInvalidTokenClaims    = errors.New("invalid token claims")
	ErrTokenExpired          = errors.New("token expired")
	ErrMissingAuthHeader     = errors.New("missing 'Authorization' header")
	ErrAuthTokenNotFound     = errors.New("auth token 'Authorization' couldn't be found")
)

// --- Database/Service Errors ---
var (
	ErrNoSnapshotFound = errors.New("no snapshot found in database")
)

// --- Handler/Request Errors ---
var (
	ErrReadRequestBody          = errors.New("couldn't read request body")
	ErrInvalidRequestJson       = errors.New("request json invalid")
	ErrInvalidRequest           = errors.New("invalid request")
	ErrMarshalTokenFailed       = errors.New("failed to marshal token")
	ErrFetchPlayerDataFailed    = errors.New("couldn't fetch player data")
	ErrMarshalPlayerFailed      = errors.New("failed to marshal player")
	ErrAuthenticatePlayerFailed = errors.New("couldn't authenticate player")
	ErrInvalidRequestBody       = errors.New("request body is not valid")
	ErrFormatResponseFailed     = errors.New("couldn't format response")
)

// --- Game Logic Errors (String return values) ---
const (
	MsgInvalidPoint           = "invalid point"
	MsgAreaOccupiedOrResolved = "you can't play in this area, its already occupied or resolved"
	MsgCellAlreadyOccupied    = "you can't play this cell, its already occupied"
	MsgCellOccupiedBeforePlay = "cell was occupied before the play could be completed"
	MsgOutOfBounds            = "point out of bounds of play area"
	MsgCellSetByAnother       = "this cell was set by another player before it could be set by you, try another cell"
	MsgMissingFieldsXY        = "missing required fields: X and Y"
	MsgMissingFieldsFrustum   = "missing required fields (x, y, width, height)"
)

/*
	--- Formatted Errors (fmt.Errorf) ---
	These errors contain dynamic data and are currently not candidates for constant errors:

	- auth/auth.go: "failed to check player presence: %w"
	- auth/auth.go: "name %q is already in use"
	- auth/auth.go: "failed to register player: %w"
	- auth/auth.go: "player %q doesn't exist"
	- auth/auth.go: "failed to sign token: %w"
	- game/game.go: "your team: %q has already played this game, wait until the other team plays"
	- game/game.go: "position (%d, %d) is out of bounds for area: (%d, %d)"
	- handlers/utils.go: "couldn't fetch player data: %w"
*/
