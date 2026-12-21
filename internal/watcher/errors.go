package watcher

import "log"

func logErr(err error, ctx string) {
	if err != nil {
		log.Printf("⚠️  %s: %v", ctx, err)
	}
}
