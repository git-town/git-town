package print

import (
	"io"

	"github.com/charmbracelet/x/ansi"
)

// Progress reports the progress of a Git Town command to terminals that support OSC 9;4.
type Progress struct {
	completed   int
	enabled     bool
	lastPercent int
	output      io.Writer
}

func NewProgress(output io.Writer, enabled bool) Progress {
	return Progress{completed: 0, enabled: enabled, lastPercent: 0, output: output}
}

func (self *Progress) Clear() {
	self.write(ansi.ResetProgressBar)
}

func (self *Progress) Start() {
	self.write(ansi.SetProgressBar(0))
}

// StepFinished never moves the bar backwards, even when opcodes get prepended.
func (self *Progress) StepFinished(remaining int) {
	self.completed++
	percent := self.completed * 100 / (self.completed + remaining)
	if percent > self.lastPercent {
		self.lastPercent = percent
		self.write(ansi.SetProgressBar(percent))
	}
}

func (self *Progress) write(sequence string) {
	if self.enabled {
		_, _ = self.output.Write([]byte(sequence))
	}
}
