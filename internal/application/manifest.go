package application

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

type manifestDTO struct {
	Applicant     applicantDTO `json:"applicant"`
	Project       projectDTO   `json:"project"`
	Metrics       metricsDTO   `json:"metrics"`
	Interests     []string     `json:"interests"`
	APICreditPlan string       `json:"api_credit_plan"`
	ExtraNotes    string       `json:"extra_notes"`
}

type applicantDTO struct {
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	Email          string `json:"email"`
	GitHubUsername string `json:"github_username"`
	Role           string `json:"role"`
	OpenAIOrgID    string `json:"openai_org_id"`
}

type projectDTO struct {
	Name          string `json:"name"`
	RepositoryURL string `json:"repository_url"`
	License       string `json:"license"`
}

type metricsDTO struct {
	Stars             int      `json:"stars"`
	Forks             int      `json:"forks"`
	MonthlyDownloads  int      `json:"monthly_downloads"`
	LatestRelease     string   `json:"latest_release"`
	ActiveMaintenance []string `json:"active_maintenance"`
	EcosystemImpact   string   `json:"ecosystem_importance"`
}

func ParseManifest(raw []byte) (Manifest, error) {
	var dto manifestDTO
	decoder := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&dto); err != nil {
		return Manifest{}, fmt.Errorf("decode manifest: %w", err)
	}
	return dto.toManifest()
}

func (dto manifestDTO) toManifest() (Manifest, error) {
	apiCreditPlan, err := requireText("api_credit_plan", dto.APICreditPlan)
	if err != nil {
		return Manifest{}, err
	}
	project, err := dto.Project.toProject()
	if err != nil {
		return Manifest{}, err
	}
	applicant, err := dto.Applicant.toApplicant()
	if err != nil {
		return Manifest{}, err
	}
	metrics, err := dto.Metrics.toMetrics()
	if err != nil {
		return Manifest{}, err
	}
	interests, err := parseInterests(dto.Interests)
	if err != nil {
		return Manifest{}, err
	}
	return Manifest{
		APICreditPlan: apiCreditPlan,
		Applicant:     applicant,
		ExtraNotes:    strings.TrimSpace(dto.ExtraNotes),
		Interests:     interests,
		Metrics:       metrics,
		Project:       project,
	}, nil
}

func (dto applicantDTO) toApplicant() (Applicant, error) {
	email, err := requireText("email", dto.Email)
	if err != nil {
		return Applicant{}, err
	}
	firstName, err := requireText("first_name", dto.FirstName)
	if err != nil {
		return Applicant{}, err
	}
	lastName, err := requireText("last_name", dto.LastName)
	if err != nil {
		return Applicant{}, err
	}
	openAIOrgID, err := requireText("openai_org_id", dto.OpenAIOrgID)
	if err != nil {
		return Applicant{}, err
	}
	username, err := NewGitHubUsername(dto.GitHubUsername)
	if err != nil {
		return Applicant{}, err
	}
	role, err := NewRole(dto.Role)
	if err != nil {
		return Applicant{}, err
	}
	return Applicant{
		Email:          email,
		FirstName:      firstName,
		GitHubUsername: username,
		LastName:       lastName,
		OpenAIOrgID:    openAIOrgID,
		Role:           role,
	}, nil
}

func (dto projectDTO) toProject() (Project, error) {
	license, err := requireText("license", dto.License)
	if err != nil {
		return Project{}, err
	}
	name, err := NewProjectName(dto.Name)
	if err != nil {
		return Project{}, err
	}
	repositoryURL, err := NewRepositoryURL(dto.RepositoryURL)
	if err != nil {
		return Project{}, err
	}
	return Project{
		License:       license,
		Name:          name,
		RepositoryURL: repositoryURL,
	}, nil
}

func (dto metricsDTO) toMetrics() (Metrics, error) {
	if dto.Stars < 0 || dto.Forks < 0 || dto.MonthlyDownloads < 0 {
		return Metrics{}, fmt.Errorf("negative metrics: %w", ErrInvalidManifest)
	}
	ecosystemImpact, err := requireText("ecosystem_importance", dto.EcosystemImpact)
	if err != nil {
		return Metrics{}, err
	}
	latestRelease, err := requireText("latest_release", dto.LatestRelease)
	if err != nil {
		return Metrics{}, err
	}
	activeMaintenance := cleanNonEmptyList(dto.ActiveMaintenance)
	if len(activeMaintenance) == 0 {
		return Metrics{}, fmt.Errorf("active_maintenance: %w", ErrMissingField)
	}
	return Metrics{
		ActiveMaintenance: activeMaintenance,
		EcosystemImpact:   ecosystemImpact,
		Forks:             dto.Forks,
		LatestRelease:     latestRelease,
		MonthlyDownloads:  dto.MonthlyDownloads,
		Stars:             dto.Stars,
	}, nil
}

func parseInterests(raw []string) ([]Interest, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("interests is empty: %w", ErrInvalidManifest)
	}
	interests := make([]Interest, 0, len(raw))
	for _, value := range raw {
		interest, err := NewInterest(value)
		if err != nil {
			return nil, err
		}
		interests = append(interests, interest)
	}
	return interests, nil
}

func requireText(field string, raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", fmt.Errorf("%s: %w", field, ErrMissingField)
	}
	return value, nil
}

func cleanNonEmptyList(raw []string) []string {
	items := make([]string, 0, len(raw))
	for _, value := range raw {
		clean := strings.TrimSpace(value)
		if clean != "" {
			items = append(items, clean)
		}
	}
	return items
}
