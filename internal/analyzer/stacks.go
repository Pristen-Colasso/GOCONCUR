package analyzer

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

// ParseGoroutineProfile parses a goroutine profile in the pprof text format (debug=1).
func ParseGoroutineProfile(data []byte) ([]model.StackSignature, error) {
	lines := strings.Split(string(data), "\n")
	var signatures []model.StackSignature

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if idx := strings.Index(line, " @ "); idx != -1 {
			countStr := strings.TrimSpace(line[:idx])
			count, err := strconv.Atoi(countStr)
			if err != nil {
				continue
			}

			var frames []model.StackFrame
			for j := i + 1; j < len(lines); j++ {
				nextLine := strings.TrimSpace(lines[j])
				if !strings.HasPrefix(nextLine, "#") {
					break
				}
				if frame := parseFrame(nextLine); frame != nil {
					frames = append(frames, *frame)
				}
				i = j
			}

			sig := model.StackSignature{
				Count:  count,
				Frames: frames,
				ID:     generateSignatureID(frames),
			}
			signatures = append(signatures, sig)
		}
	}

	return signatures, nil
}

// ParseMutexProfile parses a mutex contention profile in the pprof text format.
// Returns contention hotspots with their event counts.
func ParseMutexProfile(data []byte) ([]model.MutexContention, error) {
	lines := strings.Split(string(data), "\n")
	var contentions []model.MutexContention

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if idx := strings.Index(line, " @ "); idx != -1 {
			countStr := strings.TrimSpace(line[:idx])
			count, err := strconv.Atoi(countStr)
			if err != nil {
				continue
			}

			var frames []model.StackFrame
			for j := i + 1; j < len(lines); j++ {
				nextLine := strings.TrimSpace(lines[j])
				if !strings.HasPrefix(nextLine, "#") {
					break
				}
				if frame := parseFrame(nextLine); frame != nil {
					frames = append(frames, *frame)
				}
				i = j
			}

			contention := model.MutexContention{
				Count:  count,
				Frames: frames,
				ID:     generateSignatureID(frames),
			}
			contentions = append(contentions, contention)
		}
	}

	return contentions, nil
}

// ParseBlockProfile parses a blocking profile in the pprof text format.
// Returns blocking hotspots with their total blocked duration in nanoseconds.
func ParseBlockProfile(data []byte) ([]model.BlockContention, error) {
	lines := strings.Split(string(data), "\n")
	var contentions []model.BlockContention

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if idx := strings.Index(line, " @ "); idx != -1 {
			durationStr := strings.TrimSpace(line[:idx])
			duration, err := strconv.ParseInt(durationStr, 10, 64)
			if err != nil {
				continue
			}

			var frames []model.StackFrame
			for j := i + 1; j < len(lines); j++ {
				nextLine := strings.TrimSpace(lines[j])
				if !strings.HasPrefix(nextLine, "#") {
					break
				}
				if frame := parseFrame(nextLine); frame != nil {
					frames = append(frames, *frame)
				}
				i = j
			}

			contention := model.BlockContention{
				DurationNanos: duration,
				Frames:        frames,
				ID:            generateSignatureID(frames),
			}
			contentions = append(contentions, contention)
		}
	}

	return contentions, nil
}

func parseFrame(line string) *model.StackFrame {
	line = strings.TrimPrefix(line, "#")
	line = strings.TrimSpace(line)

	parts := strings.Split(line, "\t")
	if len(parts) < 3 {
		return nil
	}

	funcName := parts[1]
	fileLine := parts[2]

	file := fileLine
	lineNum := 0
	if idx := strings.LastIndex(fileLine, ":"); idx != -1 {
		file = fileLine[:idx]
		if n, err := strconv.Atoi(fileLine[idx+1:]); err == nil {
			lineNum = n
		}
	}

	return &model.StackFrame{
		Function: funcName,
		File:     file,
		Line:     lineNum,
	}
}

func generateSignatureID(frames []model.StackFrame) string {
	var b strings.Builder
	for _, f := range frames {
		b.WriteString(f.Function)
		b.WriteByte('\n')
	}
	hash := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(hash[:8])
}
