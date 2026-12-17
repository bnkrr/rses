package logstream

import "strings"

const (
	RunStartPrefix = "--- rses run started "
	RunStartSuffix = " ---"
)

func IsRunStart(line string) bool {
	return strings.HasPrefix(line, RunStartPrefix)
}

func LatestRun(content string) string {
	latest := -1
	for offset := 0; offset < len(content); {
		if IsRunStart(content[offset:]) {
			latest = offset
		}
		next := strings.IndexByte(content[offset:], '\n')
		if next < 0 {
			break
		}
		offset += next + 1
	}
	if latest < 0 {
		return content
	}
	return content[latest:]
}
