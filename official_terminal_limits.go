package main

// Environment limits apply both to initial allocation and measured resizes.
type terminalEnvironment struct {
	MaxCols int `json:"maxCols"`
	MaxRows int `json:"maxRows"`
}

func (e terminalEnvironment) size(cols, rows int) (int, int) {
	return max(1, min(cols, e.MaxCols)), max(1, min(rows, e.MaxRows))
}
