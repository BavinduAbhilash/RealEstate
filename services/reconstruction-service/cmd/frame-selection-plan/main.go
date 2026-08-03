package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type frameMetric struct {
	Frame       int     `json:"frame"`
	TimeSeconds float64 `json:"timeSeconds"`
	Blur        float64 `json:"blur"`
	Motion      float64 `json:"motion"`
	Score       float64 `json:"score"`
}

type selectionPlan struct {
	Strategy      string        `json:"strategy"`
	SourceFrames  int           `json:"sourceFrames"`
	SelectedCount int           `json:"selectedCount"`
	Notes         []string      `json:"notes"`
	Frames        []frameMetric `json:"frames"`
}

var (
	blurFramePattern   = regexp.MustCompile(`^frame:(\d+).*pts_time:([0-9.]+)`)
	blurValuePattern   = regexp.MustCompile(`^lavfi\.blur=([0-9.]+)`)
	motionFramePattern = regexp.MustCompile(`^Frame (\d+)`)
	localMotionPattern = regexp.MustCompile(`\(LM (-?\d+) (-?\d+) `)
)

func main() {
	blurPath := flag.String("blur", "", "ffmpeg blurdetect metadata file")
	motionPath := flag.String("motion", "", "vidstabdetect ASCII transform file")
	strategy := flag.String("strategy", "stability", "selection strategy: stability or coverage")
	count := flag.Int("count", 300, "number of frames to select")
	outputPath := flag.String("output", "", "output JSON path")
	flag.Parse()

	if *blurPath == "" || *motionPath == "" || *outputPath == "" {
		fatal("-blur, -motion, and -output are required")
	}
	if *strategy != "stability" && *strategy != "coverage" {
		fatal("-strategy must be stability or coverage")
	}

	frames, err := readBlurMetrics(*blurPath)
	if err != nil {
		fatal(err.Error())
	}
	if *count < 1 || *count > len(frames) {
		fatal(fmt.Sprintf("-count must be between 1 and %d", len(frames)))
	}
	if err := addMotionMetrics(*motionPath, frames); err != nil {
		fatal(err.Error())
	}

	blurLow, blurHigh := quantileBounds(frames, func(frame frameMetric) float64 { return frame.Blur })
	motionLow, motionHigh := quantileBounds(frames, func(frame frameMetric) float64 { return frame.Motion })
	for i := range frames {
		blurScore := normalize(frames[i].Blur, blurLow, blurHigh)
		motionScore := normalize(frames[i].Motion, motionLow, motionHigh)
		frames[i].Score = 0.72*blurScore + 0.28*motionScore
	}

	var selected []frameMetric
	var notes []string
	if *strategy == "stability" {
		selected = selectStability(frames, *count)
		notes = []string{
			"One frame is selected from each equal-duration interval.",
			"Lower blur and lower camera motion are preferred inside each interval.",
			"Chronological whole-video coverage is preserved.",
		}
	} else {
		selected = selectCoverage(frames, *count, motionHigh)
		notes = []string{
			"Selection targets are distributed by measured camera movement, with a time-based floor.",
			"Turns and viewpoint changes receive more samples than nearly stationary segments.",
			"The sharpest nearby frame is preferred and chronological order is preserved.",
		}
	}

	plan := selectionPlan{
		Strategy:      *strategy,
		SourceFrames:  len(frames),
		SelectedCount: len(selected),
		Notes:         notes,
		Frames:        selected,
	}
	contents, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		fatal(err.Error())
	}
	contents = append(contents, '\n')
	if err := os.WriteFile(*outputPath, contents, 0o644); err != nil {
		fatal(err.Error())
	}
}

func readBlurMetrics(path string) ([]frameMetric, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open blur metrics: %w", err)
	}
	defer file.Close()

	frames := make([]frameMetric, 0, 1200)
	var pending *frameMetric
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if match := blurFramePattern.FindStringSubmatch(line); match != nil {
			frame, _ := strconv.Atoi(match[1])
			timestamp, _ := strconv.ParseFloat(match[2], 64)
			pending = &frameMetric{Frame: frame, TimeSeconds: timestamp}
			continue
		}
		if match := blurValuePattern.FindStringSubmatch(line); match != nil && pending != nil {
			pending.Blur, _ = strconv.ParseFloat(match[1], 64)
			frames = append(frames, *pending)
			pending = nil
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read blur metrics: %w", err)
	}
	if len(frames) == 0 {
		return nil, fmt.Errorf("no blur metrics found in %s", path)
	}
	for index, frame := range frames {
		if frame.Frame != index {
			return nil, fmt.Errorf("blur metrics are not contiguous at index %d (frame %d)", index, frame.Frame)
		}
	}
	return frames, nil
}

func addMotionMetrics(path string, frames []frameMetric) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open motion metrics: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	matchedFrames := 0
	for scanner.Scan() {
		line := scanner.Text()
		frameMatch := motionFramePattern.FindStringSubmatch(line)
		if frameMatch == nil {
			continue
		}
		frameNumber, _ := strconv.Atoi(frameMatch[1])
		frameIndex := frameNumber - 1
		if frameIndex < 0 || frameIndex >= len(frames) {
			continue
		}
		vectors := localMotionPattern.FindAllStringSubmatch(line, -1)
		dx := make([]float64, 0, len(vectors))
		dy := make([]float64, 0, len(vectors))
		for _, vector := range vectors {
			x, _ := strconv.ParseFloat(vector[1], 64)
			y, _ := strconv.ParseFloat(vector[2], 64)
			dx = append(dx, x)
			dy = append(dy, y)
		}
		if len(dx) > 0 {
			medianX := median(dx)
			medianY := median(dy)
			frames[frameIndex].Motion = math.Hypot(medianX, medianY)
		}
		matchedFrames++
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read motion metrics: %w", err)
	}
	if matchedFrames < len(frames)/2 {
		return fmt.Errorf("motion metrics only matched %d of %d frames", matchedFrames, len(frames))
	}
	return nil
}

func selectStability(frames []frameMetric, count int) []frameMetric {
	selected := make([]frameMetric, 0, count)
	for bin := 0; bin < count; bin++ {
		start := bin * len(frames) / count
		end := (bin + 1) * len(frames) / count
		if end <= start {
			end = start + 1
		}
		best := frames[start]
		for index := start + 1; index < end; index++ {
			if frames[index].Score < best.Score {
				best = frames[index]
			}
		}
		selected = append(selected, best)
	}
	return selected
}

func selectCoverage(frames []frameMetric, count int, motionCap float64) []frameMetric {
	weights := make([]float64, len(frames))
	cumulative := make([]float64, len(frames))
	total := 0.0
	for index, frame := range frames {
		motion := math.Min(frame.Motion, motionCap)
		weights[index] = 0.35 + motion
		total += weights[index]
		cumulative[index] = total
	}

	selected := make([]frameMetric, 0, count)
	previous := -1
	for slot := 0; slot < count; slot++ {
		target := total * (float64(slot) + 0.5) / float64(count)
		nominal := sort.Search(len(cumulative), func(index int) bool { return cumulative[index] >= target })
		if nominal >= len(frames) {
			nominal = len(frames) - 1
		}
		remaining := count - slot - 1
		minimum := previous + 1
		maximum := len(frames) - remaining - 1
		start := max(minimum, nominal-2)
		end := min(maximum, nominal+2)
		if start > end {
			start = min(maximum, maximum)
			end = start
		}
		bestIndex := start
		bestScore := math.Inf(1)
		for index := start; index <= end; index++ {
			distance := math.Abs(cumulative[index]-target) / math.Max(total/float64(count), 1)
			score := 0.82*frames[index].Score + 0.18*distance
			if score < bestScore {
				bestIndex = index
				bestScore = score
			}
		}
		selected = append(selected, frames[bestIndex])
		previous = bestIndex
	}
	return selected
}

func quantileBounds(frames []frameMetric, value func(frameMetric) float64) (float64, float64) {
	values := make([]float64, len(frames))
	for index, frame := range frames {
		values[index] = value(frame)
	}
	sort.Float64s(values)
	low := values[int(float64(len(values)-1)*0.05)]
	high := values[int(float64(len(values)-1)*0.95)]
	return low, high
}

func normalize(value, low, high float64) float64 {
	if high <= low {
		return 0
	}
	return math.Max(0, math.Min(1, (value-low)/(high-low)))
}

func median(values []float64) float64 {
	sort.Float64s(values)
	middle := len(values) / 2
	if len(values)%2 == 1 {
		return values[middle]
	}
	return (values[middle-1] + values[middle]) / 2
}

func fatal(message string) {
	_, _ = fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
