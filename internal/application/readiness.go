package application

import "fmt"

type ReadinessReport struct {
	Ready    bool
	Evidence []string
	Blockers []string
}

func EvaluateReadiness(manifest Manifest) ReadinessReport {
	evidence := publicMetricEvidence(manifest.Metrics)
	if len(evidence) == 0 {
		return ReadinessReport{
			Ready: false,
			Blockers: []string{
				"no public usage metrics yet; build stars, forks, downloads, or another public adoption signal before submitting",
			},
		}
	}
	return ReadinessReport{
		Ready:    true,
		Evidence: evidence,
	}
}

func publicMetricEvidence(metrics Metrics) []string {
	evidence := make([]string, 0, 3)
	if metrics.Stars > 0 {
		evidence = append(evidence, fmt.Sprintf("%d stars", metrics.Stars))
	}
	if metrics.Forks > 0 {
		evidence = append(evidence, fmt.Sprintf("%d forks", metrics.Forks))
	}
	if metrics.MonthlyDownloads > 0 {
		evidence = append(evidence, fmt.Sprintf("%d monthly downloads", metrics.MonthlyDownloads))
	}
	return evidence
}
