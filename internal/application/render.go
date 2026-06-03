package application

import (
	"fmt"
	"strings"
)

const formLimit = 500

type FormField struct {
	Name  string
	Value string
}

type Draft struct {
	FormFields []FormField
	Markdown   string
}

func RenderApplicationDraft(manifest Manifest) Draft {
	why := fitFormLimit(renderWhy(manifest))
	apiPlan := fitFormLimit(manifest.APICreditPlan)
	extra := fitFormLimit(manifest.ExtraNotes)
	fields := []FormField{
		{Name: "First name", Value: manifest.Applicant.FirstName},
		{Name: "Last name", Value: manifest.Applicant.LastName},
		{Name: "Email", Value: manifest.Applicant.Email},
		{Name: "GitHub username", Value: manifest.Applicant.GitHubUsername.String()},
		{Name: "GitHub repository URL", Value: manifest.Project.RepositoryURL.String()},
		{Name: "Role", Value: manifest.Applicant.Role.Label()},
		{Name: "Why this repository qualifies", Value: why},
		{Name: "Interests", Value: renderInterests(manifest.Interests)},
		{Name: "OpenAI organization ID", Value: manifest.Applicant.OpenAIOrgID},
		{Name: "API credit usage", Value: apiPlan},
		{Name: "Additional notes", Value: extra},
	}
	return Draft{FormFields: fields, Markdown: renderMarkdown(manifest, fields)}
}

func renderWhy(manifest Manifest) string {
	return fmt.Sprintf(
		"%s is a public %s OSS project at %s. Public signals: %d stars, %d forks, %d monthly downloads, latest release %s. Ecosystem role: %s",
		manifest.Project.Name.String(),
		manifest.Project.License,
		manifest.Project.RepositoryURL.String(),
		manifest.Metrics.Stars,
		manifest.Metrics.Forks,
		manifest.Metrics.MonthlyDownloads,
		manifest.Metrics.LatestRelease,
		manifest.Metrics.EcosystemImpact,
	)
}

func renderInterests(interests []Interest) string {
	labels := make([]string, 0, len(interests))
	for _, interest := range interests {
		labels = append(labels, interest.Label())
	}
	return strings.Join(labels, ", ")
}

func renderMarkdown(manifest Manifest, fields []FormField) string {
	var builder strings.Builder
	builder.WriteString("# Codex for OSS application draft\n\n")
	builder.WriteString("Submit only truthful public evidence. Do not apply as a maintainer or contributor unless the public repository proves that role.\n\n")
	if !isSubmissionReady(manifest.Metrics) {
		builder.WriteString("## Readiness\n\n")
		builder.WriteString("Not ready for submission yet. Publish the repository first, create real releases, and build public usage or contribution evidence before applying.\n\n")
	}
	builder.WriteString("## Form fields\n\n")
	for _, field := range fields {
		builder.WriteString("### ")
		builder.WriteString(field.Name)
		builder.WriteString("\n\n```text\n")
		builder.WriteString(field.Value)
		builder.WriteString("\n```\n\n")
	}
	builder.WriteString("## Maintenance evidence to keep updated\n\n")
	for _, item := range manifest.Metrics.ActiveMaintenance {
		builder.WriteString("- ")
		builder.WriteString(item)
		builder.WriteString("\n")
	}
	return builder.String()
}

func isSubmissionReady(metrics Metrics) bool {
	return metrics.Stars > 0 || metrics.Forks > 0 || metrics.MonthlyDownloads > 0
}

func fitFormLimit(value string) string {
	clean := strings.TrimSpace(value)
	if len(clean) <= formLimit {
		return clean
	}
	suffix := "..."
	return clean[:formLimit-len(suffix)] + suffix
}
