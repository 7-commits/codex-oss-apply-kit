package application

import "errors"

var (
	ErrMissingField          = errors.New("application: missing required field")
	ErrInvalidGitHubUsername = errors.New("application: invalid GitHub username")
	ErrInvalidRepositoryURL  = errors.New("application: invalid repository URL")
	ErrInvalidRole           = errors.New("application: invalid role")
	ErrInvalidInterest       = errors.New("application: invalid interest")
	ErrInvalidManifest       = errors.New("application: invalid manifest")
)
