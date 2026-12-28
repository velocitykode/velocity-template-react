package main

import "go.vel.build/velocity/config"

// Config is the app's settings, read from the environment and .env. The
// framework reads the fields it knows by name, such as DBURL and
// SessionDriver.
type Config struct {
	// Name is the app's display name (APP_NAME).
	Name string `env:"APP_NAME" default:"Velocity"`
	// AppKey seals sessions (APP_KEY). go run . key generate writes one to
	// .env, and the first run in a source checkout writes one when it is
	// missing. A new key ends every session.
	AppKey config.Secret `env:"APP_KEY"`

	// DBURL is the database, such as sqlite://database/app.db or
	// postgres://user@127.0.0.1:5432/app?sslmode=disable (DB_URL).
	DBURL config.Secret `env:"DB_URL"`

	// AssetsManifest is the Bun build metafile the pages load their scripts
	// from (ASSETS_MANIFEST). Empty gives pages no asset tags.
	AssetsManifest string `env:"ASSETS_MANIFEST" default:"public/build/meta.json"`

	// WebAddr is the address the server listens on (APP_ADDR).
	WebAddr string `env:"APP_ADDR" default:":4000"`

	// WebProxies are the address ranges of your load balancer, such as
	// 10.0.1.0/24 (WEB_PROXIES). Only a request from one of them may name the
	// visitor's address in X-Forwarded-For.
	WebProxies []string `env:"WEB_PROXIES" default:""`

	// CacheDriver, StorageDriver, SessionDriver and RateLimitDriver pick
	// the drivers drivers.go links (CACHE_DRIVER, STORAGE_DRIVER,
	// SESSION_DRIVER, RATELIMIT_DRIVER).
	CacheDriver     string `env:"CACHE_DRIVER"`
	StorageDriver   string `env:"STORAGE_DRIVER"`
	SessionDriver   string `env:"SESSION_DRIVER"`
	RateLimitDriver string `env:"RATELIMIT_DRIVER"`

	// CacheURL is the redis server for CACHE_DRIVER=redis, such as
	// rediss://app:secret@cache.example.com:6379 (CACHE_URL).
	CacheURL config.Secret `env:"CACHE_URL" default:""`

	// StorageBucket is the private S3 bucket for STORAGE_DRIVER=s3, and
	// StorageRegion its AWS Region (STORAGE_BUCKET, STORAGE_REGION). The AWS
	// SDK finds the credentials.
	StorageBucket string `env:"STORAGE_BUCKET" default:""`
	StorageRegion string `env:"STORAGE_REGION" default:""`

	// SessionDir is where the file session driver keeps sessions
	// (SESSION_DIR).
	SessionDir string `env:"SESSION_DIR" default:"storage/sessions"`
}
