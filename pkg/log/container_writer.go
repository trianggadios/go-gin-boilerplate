package log

import (
	"io"
	"os"
	"time"
)

// NewContainerWriter return Writer implementer that write logs to os.Stdout
// and set given lvl as the log Level.
func NewContainerWriter(lvl Level) Writer {
	return &containerOutput{lvl: lvl}
}

type containerOutput struct {
	lvl Level
}

func (c *containerOutput) Writer() io.Writer     { return os.Stdout }
func (c *containerOutput) Output() Output        { return CONTAINER }
func (c *containerOutput) Level() Level          { return c.lvl }
func (c *containerOutput) Wait(_ time.Duration)  {}
func (c *containerOutput) Flush(_ time.Duration) {}
