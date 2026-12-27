package analyzer

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

var stackGroupHeader = regexp.MustCompile(`^(\d+) @(?:\s|$)`)
var functionOffset = regexp.MustCompile(`\+0x[0-9a-fA-F]+$`)

// ParseGoroutineProfile parses pprof debug=1 output and aggregates groups with
// the same normalized function sequence.
func ParseGoroutineProfile(data []byte) ([]model.StackSignature, error) {
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	var signatures []model.StackSignature
	signatureIndexes := make(map[string]int)
	var current *model.StackSignature
	currentHeaderLine := 0
	lineNumber := 0

	addCurrent := func() error {
		if current == nil {
			return nil
		}
		if len(current.Frames) == 0 {
			return fmt.Errorf("stack group on profile line %d has no parseable frames", currentHeaderLine)
		}

		current.ID = generateSignatureID(current.Frames)
		if index, ok := signatureIndexes[current.ID]; ok {
			if current.Count > int(^uint(0)>>1)-signatures[index].Count {
				return fmt.Errorf("goroutine count overflow for signature %s", current.ID)
			}
			signatures[index].Count += current.Count
		} else {
			signatureIndexes[current.ID] = len(signatures)
			signatures = append(signatures, *current)
		}
		current = nil
		return nil
	}

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		header := stackGroupHeader.FindStringSubmatch(line)
		switch {
		case header != nil:
			if err := addCurrent(); err != nil {
				return nil, err
			}
			count, err := strconv.Atoi(header[1])
			if err != nil || count <= 0 {
				return nil, fmt.Errorf("invalid goroutine count on profile line %d: %q", lineNumber, header[1])
			}
			currentHeaderLine = lineNumber
			current = &model.StackSignature{Count: count}
		case current != nil && strings.HasPrefix(line, "#"):
			if frame, ok := parseFrame(line); ok {
				current.Frames = append(current.Frames, frame)
			}
		case current != nil:
			if err := addCurrent(); err != nil {
				return nil, err
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read goroutine profile: %w", err)
	}
	if err := addCurrent(); err != nil {
		return nil, err
	}
	return signatures, nil
}

func parseFrame(line string) (model.StackFrame, bool) {
	fields := strings.Split(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "#")), "\t")
	if len(fields) < 2 {
		return model.StackFrame{}, false
	}

	function := strings.TrimSpace(fields[1])
	function = functionOffset.ReplaceAllString(function, "")
	if function == "" {
		return model.StackFrame{}, false
	}

	frame := model.StackFrame{Function: function}
	if len(fields) >= 3 {
		fileLine := strings.TrimSpace(fields[2])
		if separator := strings.LastIndex(fileLine, ":"); separator >= 0 {
			frame.File = fileLine[:separator]
			frame.Line, _ = strconv.Atoi(fileLine[separator+1:])
		} else {
			frame.File = fileLine
		}
	}

	return frame, true
}

func generateSignatureID(frames []model.StackFrame) string {
	var functions strings.Builder
	for _, frame := range frames {
		functions.WriteString(frame.Function)
		functions.WriteByte('\n')
	}
	hash := sha256.Sum256([]byte(functions.String()))
	return hex.EncodeToString(hash[:8])
}
