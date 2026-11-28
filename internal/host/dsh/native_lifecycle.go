package dsh

import "context"

// QuitInspection describes all tasks the owning Host would interrupt on exit.
type QuitInspection struct {
	ActiveTasks    bool `json:"activeTasks"`
	ScheduledTasks bool `json:"scheduledTasks"`
}

// InspectQuit queries agent turns, queued work, background jobs and schedules.
func (c *Client) InspectQuit(ctx context.Context) (QuitInspection, error) {
	var result QuitInspection
	err := c.call(ctx, command{Op: "inspect-quit"}, &result)
	return result, err
}

// WaitClosed waits for the runtime process itself, rather than its close reply.
func (c *Client) WaitClosed(ctx context.Context) error {
	if c == nil {
		return nil
	}
	select {
	case <-c.done:
		return nil
	default:
	}
	select {
	case <-c.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
