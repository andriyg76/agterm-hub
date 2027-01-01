package hooks

// claude is whether the Claude that started this hook still reads it. A restart of its pane can keep the process and
// close only the pipe.
func (c *client) claude() bool { return c.Parent() == c.parent && open(c.stderr) }
