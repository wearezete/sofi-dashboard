package models

import "errors"

var (
	ErrSeasonNotFound    = errors.New("season not found")
	ErrSeasonNotEligible = errors.New("season not found or monitoring disabled")

	ErrSeasonConflict = errors.New("season conflict")

	ErrInvalidSeason       = errors.New("invalid season")
	ErrInvalidSeasonSource = errors.New("invalid season source")
	ErrCompetitionNotFound = errors.New("competition not fount")

	ErrInvalidContentType = errors.New("content type must be application/json")
	ErrInvalidJSON        = errors.New("invalid JSON body")

	ErrInvalidID     = errors.New("invalid ID")
	ErrRequiredField = errors.New("required field")

	ErrInvalidHTTPConfig = errors.New("invalid HTTP configuration")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrInvalidAdminToken = errors.New("invalid admin token")
	ErrInternalServer    = errors.New("internal server error")

	ErrTeamNotFound = errors.New("team not found")
	ErrInvalidTeam  = errors.New("invalid team")

	ErrInvalidAPIConfig = errors.New("invalid API configuration")
)
