package domain

import "errors"

var (
	// General application errors
	ErrUnknown              = errors.New("unknown error")
	ErrInternal             = errors.New("internal server error")
	ErrNotImplemented       = errors.New("not implemented")
	ErrInvalidConfiguration = errors.New("invalid configuration")
	ErrServiceUnavailable   = errors.New("service unavailable")
	ErrTimeout              = errors.New("operation timeout")

	// Repository/storage errors
	ErrRecordNotFound      = errors.New("record not found")
	ErrRecordAlreadyExists = errors.New("record already exists")
	ErrNoRowsAffected      = errors.New("no rows affected")
	ErrDatabaseConnection  = errors.New("database connection failed")
	ErrMigrationFailed     = errors.New("database migration failed")

	// Validation errors
	ErrValidationFailed = errors.New("validation failed")
	ErrInvalidInput     = errors.New("invalid input")
	ErrInvalidFormat    = errors.New("invalid format")
	ErrEmptyValue       = errors.New("empty value not allowed")
	ErrOutOfRange       = errors.New("value out of range")

	// Authentication & authorization errors
	ErrUnauthorized          = errors.New("unauthorized access")
	ErrAuthenticationFailed  = errors.New("authentication failed")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrPermissionDenied      = errors.New("permission denied")
	ErrInvalidToken          = errors.New("invalid token")
	ErrTokenExpired          = errors.New("token expired")
	ErrTokenRevoked          = errors.New("token revoked")
	ErrNotAuthenticated      = errors.New("not authenticated")
	ErrInvalidBearerToken    = errors.New("invalid bearer token")
	ErrInvalidAccessToken    = errors.New("invalid access token")
	ErrInvalidRefreshToken   = errors.New("invalid refresh token")
	ErrInvalidIDToken        = errors.New("invalid ID token")
	ErrInvalidSession        = errors.New("invalid session")
	ErrNoAuthorizationHeader = errors.New("authorization header not provided")
	ErrUnsupportedTokenType  = errors.New("unsupported token type")
	ErrNoTokenProvided       = errors.New("no token provided")
	ErrInvalidAuthMethod     = errors.New("invalid authentication method")
	ErrInvalidAudience       = errors.New("invalid audience")
	ErrInvalidIssuer         = errors.New("invalid issuer")
	ErrInvalidSubject        = errors.New("invalid subject")

	// User-related errors
	ErrUserNotFound         = errors.New("user not found")
	ErrUserAlreadyExists    = errors.New("user already exists")
	ErrUserInactive         = errors.New("user account is inactive")
	ErrUserSuspended        = errors.New("user account is suspended")
	ErrUserDeleted          = errors.New("user account is deleted")
	ErrUserLocked           = errors.New("user account is locked")
	ErrInvalidEmail         = errors.New("invalid email address")
	ErrInvalidUsername      = errors.New("invalid username")
	ErrInvalidPassword      = errors.New("invalid password")
	ErrPasswordTooShort     = errors.New("password is too short")
	ErrPasswordTooLong      = errors.New("password is too long")
	ErrPasswordComplexity   = errors.New("password does not meet complexity requirements")
	ErrInvalidPhoneNumber   = errors.New("invalid phone number")
	ErrInvalidDateOfBirth   = errors.New("invalid date of birth")
	ErrInvalidGender        = errors.New("invalid gender")
	ErrEmailAlreadyVerified = errors.New("email address is already verifiied")

	// Password reset errors
	ErrPasswordResetNotFound    = errors.New("password reset token not found")
	ErrPasswordResetExpired     = errors.New("password reset token has expired")
	ErrPasswordResetInvalid     = errors.New("invalid password reset token")
	ErrPasswordResetAlreadyUsed = errors.New("password reset token has already been used")
	ErrPasswordResetNotMatching = errors.New("password reset token does not match")
	ErrPasswordResetDisabled    = errors.New("password reset is disabled")

	// Role/permission errors
	ErrRoleNotFound             = errors.New("role not found")
	ErrRoleAlreadyExists        = errors.New("role already exists")
	ErrPermissionNotFound       = errors.New("permission not found")
	ErrPermissionDeniedForRole  = errors.New("permission denied for this role")
	ErrRoleAlreadyHasPermission = errors.New("role already has this permission")
	ErrRoleNotHavePermission    = errors.New("role does not have this permission")

	// Session errors
	ErrSessionNotFound     = errors.New("session not found")
	ErrSessionExpired      = errors.New("session has expired")
	ErrSessionRevoked      = errors.New("session has been revoked")
	ErrNoActiveSessions    = errors.New("no active sessions found")
	ErrSessionNotMatching  = errors.New("session does not match")
	ErrSessionLimitReached = errors.New("maximum number of sessions reached")

	// Verification errors
	ErrVerificationNotFound     = errors.New("verification code not found")
	ErrVerificationExpired      = errors.New("verification code has expired")
	ErrVerificationInvalid      = errors.New("invalid verification code")
	ErrVerificationAlreadyUsed  = errors.New("verification code has already been used")
	ErrVerificationNotMatching  = errors.New("verification code does not match")
	ErrVerificationAttemptLimit = errors.New("too many verification attempts")
	ErrVerificationBlocked      = errors.New("verification is blocked due to too many attempts")

	// Email verification errors
	ErrEmailVerificationNotFound     = errors.New("email verification not found")
	ErrEmailVerificationExpired      = errors.New("email verification has expired")
	ErrEmailVerificationInvalid      = errors.New("invalid email verification code")
	ErrEmailVerificationAlreadyUsed  = errors.New("email verification code has already been used")
	ErrEmailVerificationNotMatching  = errors.New("email verification code does not match")
	ErrEmailVerificationAttemptLimit = errors.New("too many email verification attempts")
	ErrEmailVerificationBlocked      = errors.New("email verification is blocked due to too many attempts")
	ErrEmailVerificationNotRequested = errors.New("email verification not requested")
	ErrEmailNotVerified              = errors.New("email address is not verified")

	// SMS verification errors
	ErrSMSVerificationNotFound     = errors.New("SMS verification not found")
	ErrSMSVerificationExpired      = errors.New("SMS verification has expired")
	ErrSMSVerificationInvalid      = errors.New("invalid SMS verification code")
	ErrSMSVerificationAlreadyUsed  = errors.New("SMS verification code has already been used")
	ErrSMSVerificationNotMatching  = errors.New("SMS verification code does not match")
	ErrSMSVerificationAttemptLimit = errors.New("too many SMS verification attempts")
	ErrSMSVerificationBlocked      = errors.New("SMS verification is blocked due to too many attempts")
	ErrSMSVerificationNotRequested = errors.New("SMS verification not requested")
	ErrPhoneNumberNotVerified      = errors.New("phone number is not verified")
	ErrPhoneNumberNotAssociated    = errors.New("phone number is not associated with an account")

	// TOTP (Time-based One-Time Password) errors
	ErrTOTPInvalid = errors.New("invalid TOTP code")

	// Event-related errors
	ErrEventNotFound        = errors.New("event not found")
	ErrInvalidEventTime     = errors.New("end time must be after start time")
	ErrInvalidEventStatus   = errors.New("invalid event status")
	ErrInvalidEventPrice    = errors.New("event price cannot be negative")
	ErrInvalidEventQuantity = errors.New("invalid event ticket quantity")
)
