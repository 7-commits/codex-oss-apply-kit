package application

import (
	"fmt"
	"net/url"
	"strings"
)

type GitHubUsername struct {
	value string
}

func NewGitHubUsername(raw string) (GitHubUsername, error) {
	value := strings.TrimSpace(raw)
	if value == "" || strings.Contains(value, "/") || strings.Contains(value, " ") {
		return GitHubUsername{}, fmt.Errorf("github username %q: %w", raw, ErrInvalidGitHubUsername)
	}
	return GitHubUsername{value: value}, nil
}

func (u GitHubUsername) String() string {
	return u.value
}

type RepositoryURL struct {
	value string
}

func NewRepositoryURL(raw string) (RepositoryURL, error) {
	value := strings.TrimSpace(raw)
	parsed, err := url.Parse(value)
	if err != nil {
		return RepositoryURL{}, fmt.Errorf("parse repository URL: %w", err)
	}
	if parsed.Scheme != "https" || parsed.Host != "github.com" {
		return RepositoryURL{}, fmt.Errorf("repository URL %q: %w", raw, ErrInvalidRepositoryURL)
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return RepositoryURL{}, fmt.Errorf("repository URL %q: %w", raw, ErrInvalidRepositoryURL)
	}
	return RepositoryURL{value: value}, nil
}

func (r RepositoryURL) String() string {
	return r.value
}

type ProjectName struct {
	value string
}

func NewProjectName(raw string) (ProjectName, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ProjectName{}, fmt.Errorf("project name: %w", ErrMissingField)
	}
	return ProjectName{value: value}, nil
}

func (n ProjectName) String() string {
	return n.value
}

type Role string

const (
	RolePrimaryMaintainer Role = "primary_maintainer"
	RoleCoreContributor   Role = "core_contributor"
)

func NewRole(raw string) (Role, error) {
	switch Role(strings.TrimSpace(raw)) {
	case RolePrimaryMaintainer:
		return RolePrimaryMaintainer, nil
	case RoleCoreContributor:
		return RoleCoreContributor, nil
	default:
		return "", fmt.Errorf("role %q: %w", raw, ErrInvalidRole)
	}
}

func (r Role) Label() string {
	switch r {
	case RolePrimaryMaintainer:
		return "Primary maintainer"
	case RoleCoreContributor:
		return "Core contributor"
	default:
		return "Unknown"
	}
}

type Interest string

const (
	InterestCodexSecurity Interest = "codex_security"
	InterestAPICredits    Interest = "api_credits"
)

func NewInterest(raw string) (Interest, error) {
	switch Interest(strings.TrimSpace(raw)) {
	case InterestCodexSecurity:
		return InterestCodexSecurity, nil
	case InterestAPICredits:
		return InterestAPICredits, nil
	default:
		return "", fmt.Errorf("interest %q: %w", raw, ErrInvalidInterest)
	}
}

func (i Interest) Label() string {
	switch i {
	case InterestCodexSecurity:
		return "Codex Security"
	case InterestAPICredits:
		return "API credits"
	default:
		return "Unknown"
	}
}

type Applicant struct {
	Email          string
	FirstName      string
	GitHubUsername GitHubUsername
	LastName       string
	OpenAIOrgID    string
	Role           Role
}

type Project struct {
	License       string
	Name          ProjectName
	RepositoryURL RepositoryURL
}

type Metrics struct {
	ActiveMaintenance []string
	EcosystemImpact   string
	Forks             int
	LatestRelease     string
	MonthlyDownloads  int
	Stars             int
}

type Manifest struct {
	APICreditPlan string
	Applicant     Applicant
	ExtraNotes    string
	Interests     []Interest
	Metrics       Metrics
	Project       Project
}
