package table

// Kill stops the table goroutine at once, without saving anything, as a
// crash would (R17). Only tests may call it.
func (t *Table) Kill() { t.stop() }
