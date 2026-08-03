package reconstruction

import (
	"fmt"
	"strings"
)

type CapturePreflightInput struct {
	DurationSeconds float64             `json:"duration_seconds"`
	Width           int                 `json:"width"`
	Height          int                 `json:"height"`
	FramesPerSecond float64             `json:"frames_per_second"`
	BitrateBits     int64               `json:"bitrate_bits"`
	OriginalFile    bool                `json:"original_file"`
	MovingSubjects  bool                `json:"moving_subjects"`
	ExpectedFloors  int                 `json:"expected_floors"`
	Areas           []CaptureArea       `json:"areas"`
	Transitions     []CaptureTransition `json:"transitions"`
}

type CaptureArea struct {
	Name            string  `json:"name"`
	Floor           int     `json:"floor"`
	DurationSeconds float64 `json:"duration_seconds"`
	Loops           int     `json:"loops"`
}

type CaptureTransition struct {
	FromArea   string `json:"from_area"`
	ToArea     string `json:"to_area"`
	Continuous bool   `json:"continuous"`
}

type CapturePreflightResult struct {
	Passed                  bool     `json:"passed"`
	RequiredDurationSeconds float64  `json:"required_duration_seconds"`
	Issues                  []string `json:"issues"`
}

// EvaluateCapturePreflight is intentionally strict because a provider credit
// cannot recover geometry that the owner never captured. The thresholds favor
// complete real-estate tours over quick object-scan style uploads.
func EvaluateCapturePreflight(input CapturePreflightInput) CapturePreflightResult {
	result := CapturePreflightResult{
		RequiredDurationSeconds: float64(len(input.Areas)) * 120,
		Issues:                  []string{},
	}
	if !input.OriginalFile {
		result.Issues = append(result.Issues, "upload the original camera file, not a WhatsApp or social-media copy")
	}
	if input.Width < 1 || input.Height < 1 || min(input.Width, input.Height) < 1080 {
		result.Issues = append(result.Issues, "capture resolution must be at least 1080 pixels on the short edge")
	}
	if input.FramesPerSecond < 24 {
		result.Issues = append(result.Issues, "capture frame rate must be at least 24 fps")
	}
	if input.BitrateBits < 8_000_000 {
		result.Issues = append(result.Issues, "capture bitrate must be at least 8 Mbps")
	}
	if input.MovingSubjects {
		result.Issues = append(result.Issues, "remove moving people and pets before recording")
	}
	if input.ExpectedFloors < 1 {
		result.Issues = append(result.Issues, "expected_floors must be at least 1")
	}
	if len(input.Areas) == 0 {
		result.Issues = append(result.Issues, "declare every room and connecting area before recording")
		return result
	}

	areas := make(map[string]CaptureArea, len(input.Areas))
	floors := make(map[int]struct{}, input.ExpectedFloors)
	for _, area := range input.Areas {
		name := normalizeAreaName(area.Name)
		if name == "" {
			result.Issues = append(result.Issues, "every capture area requires a name")
			continue
		}
		if _, duplicate := areas[name]; duplicate {
			result.Issues = append(result.Issues, fmt.Sprintf("capture area %q is duplicated", area.Name))
			continue
		}
		areas[name] = area
		if area.Floor < 1 || area.Floor > input.ExpectedFloors {
			result.Issues = append(result.Issues, fmt.Sprintf("capture area %q has invalid floor %d", area.Name, area.Floor))
		} else {
			floors[area.Floor] = struct{}{}
		}
		if area.Loops < 3 {
			result.Issues = append(result.Issues, fmt.Sprintf("capture area %q needs at least 3 loops", area.Name))
		}
		if area.DurationSeconds < 120 {
			result.Issues = append(result.Issues, fmt.Sprintf("capture area %q needs at least 120 seconds of coverage", area.Name))
		}
	}
	if len(floors) != input.ExpectedFloors {
		result.Issues = append(result.Issues, fmt.Sprintf("declared areas cover %d of %d floors", len(floors), input.ExpectedFloors))
	}
	if input.DurationSeconds < result.RequiredDurationSeconds {
		result.Issues = append(result.Issues, fmt.Sprintf("video is too short for %d areas: %.0f seconds supplied, %.0f required", len(input.Areas), input.DurationSeconds, result.RequiredDurationSeconds))
	}
	if len(areas) == len(input.Areas) && !captureGraphConnected(areas, input.Transitions) {
		result.Issues = append(result.Issues, "room and floor transitions do not form one continuous connected route")
	}
	result.Passed = len(result.Issues) == 0
	return result
}

func captureGraphConnected(areas map[string]CaptureArea, transitions []CaptureTransition) bool {
	if len(areas) == 1 {
		return true
	}
	graph := make(map[string][]string, len(areas))
	for _, transition := range transitions {
		if !transition.Continuous {
			continue
		}
		from := normalizeAreaName(transition.FromArea)
		to := normalizeAreaName(transition.ToArea)
		if _, ok := areas[from]; !ok {
			continue
		}
		if _, ok := areas[to]; !ok || from == to {
			continue
		}
		graph[from] = append(graph[from], to)
		graph[to] = append(graph[to], from)
	}
	var start string
	for name := range areas {
		start = name
		break
	}
	visited := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, next := range graph[current] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return len(visited) == len(areas)
}

func normalizeAreaName(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
