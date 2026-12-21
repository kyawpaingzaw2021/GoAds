package bot

import "log"

// logErr logs a non-fatal error and continues. Used for critical DB writes
// where a failure shouldn't block the flow but we want visibility in logs.
func logErr(err error, ctx string) {
	if err != nil {
		log.Printf("⚠️  %s: %v", ctx, err)
	}
}
