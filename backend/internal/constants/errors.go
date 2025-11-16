package constants

import "errors"

// Database errors
var (
	ErrDatabaseNotInitialized = errors.New("database connection not initialized")
	ErrDatabaseOpenFailed     = errors.New("failed to open database")
	ErrDatabasePingFailed     = errors.New("failed to ping database")
)

// Redis errors
var (
	ErrRedisNotInitialized = errors.New("redis client not initialized")
	ErrRedisParseURLFailed = errors.New("failed to parse Redis URL")
	ErrRedisPingFailed     = errors.New("failed to ping Redis")
	ErrRedisGetFailed      = errors.New("failed to get link URL from cache")
	ErrRedisSetFailed      = errors.New("failed to set link URL in cache")
	ErrRedisDeleteFailed   = errors.New("failed to delete link URL from cache")
	ErrRedisLinkNotFound   = errors.New("link not found in cache")
)

// Authentication errors
var (
	ErrUserAlreadyExists  = errors.New("user with this email already exists")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrPasswordIncorrect  = errors.New("password is incorrect")
)

// Validation errors
var (
	ErrEmailRequired      = errors.New("email is required")
	ErrPasswordRequired   = errors.New("password is required")
	ErrInvalidEmailFormat = errors.New("invalid email format")
	ErrPasswordTooShort   = errors.New("password must be at least 8 characters long")
)

// Link errors
var (
	ErrLinkNotFound         = errors.New("link not found")
	ErrLinkNotFoundOrDenied = errors.New("link not found or access denied")
	ErrLinkCreateFailed     = errors.New("failed to create link")
	ErrLinkGetFailed        = errors.New("failed to get link")
	ErrLinkDeleteFailed     = errors.New("failed to delete link")
	ErrHashExists           = errors.New("hash already exists")
	ErrHashNotFound         = errors.New("hash not found")
)

// Analytics errors
var (
	ErrAnalyticsCreateFailed = errors.New("failed to create analytics")
	ErrAnalyticsQueryFailed  = errors.New("failed to query analytics")
	ErrAnalyticsScanFailed   = errors.New("failed to scan analytics")
	ErrAnalyticsCountFailed  = errors.New("failed to get analytics count")
)

// Config errors
var (
	ErrConfigFileOpenFailed           = errors.New("failed to open config file")
	ErrConfigDecodeFailed             = errors.New("failed to decode config file")
	ErrConfigValidationFailed         = errors.New("config validation failed")
	ErrConfigDatabaseURLRequired      = errors.New("database.url is required")
	ErrConfigRedisURLRequired         = errors.New("redis.url is required")
	ErrConfigJWTSecretRequired        = errors.New("jwt.secret is required")
	ErrConfigRedisTTLInSecondsNonZero = errors.New("redis.ttl_in_seconds must be greater than 0")
)

// User errors
var (
	ErrUserCreateFailed       = errors.New("failed to create user")
	ErrUserGetFailed          = errors.New("failed to get user")
	ErrEmailExistsCheckFailed = errors.New("failed to check email existence")
)

// URL errors
var (
	ErrURLRequired      = errors.New("URL is required")
	ErrInvalidURLFormat = errors.New("invalid URL format")
	ErrURLTooLong       = errors.New("URL is too long")
)
