// The drivers this app can use; .env picks one of each.
package main

import (
	_ "go.vel.build/velocity/cache/memory"
	_ "go.vel.build/velocity/cache/redis"
	_ "go.vel.build/velocity/db/postgres"
	_ "go.vel.build/velocity/db/sqlite"
	_ "go.vel.build/velocity/ratelimit/memory"
	_ "go.vel.build/velocity/session/cookie"
	_ "go.vel.build/velocity/session/file"
	_ "go.vel.build/velocity/storage/local"
)
