package authentication_service

import (
	"context"
	"database/sql"
	"errors"
	"prutya/go-api-template/internal/argon2_utils"
	"prutya/go-api-template/internal/logger"
	"time"
)

func (s *authenticationService) VerifyEmail(
	ctx context.Context,
	email string,
	otp string,
) error {
	defer withMinimumAllowedFunctionDuration(ctx, s.config.AuthenticationTimingAttackDelay)()

	logger := logger.MustFromContext(ctx)
	userRepo := s.repoFactory.NewUserRepo(s.db)

	user, err := userRepo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logger.DebugContext(ctx, ErrUserNotFound.Error(), "email", email)

			return ErrUserNotFound
		}

		return err
	}

	// Check number of attempts
	if user.EmailVerificationOtpAttempts >= s.config.AuthenticationEmailVerificationMaxAttempts {
		logger.DebugContext(ctx, ErrTooManyOTPAttempts.Error(), "user_id", user.ID)

		return ErrTooManyOTPAttempts
	}

	// Check expiration
	if !user.EmailVerificationExpiresAt.Valid {
		logger.DebugContext(ctx, ErrEmailVerificationNotRequested.Error(), "user_id", user.ID)

		// This should not be null at this point
		return ErrEmailVerificationNotRequested
	}

	if user.EmailVerificationExpiresAt.Time.Before(time.Now().UTC()) {
		logger.DebugContext(ctx, ErrEmailVerificationExpired.Error(), "user_id", user.ID)

		return ErrEmailVerificationExpired
	}

	otpOk, err := argon2_utils.Compare(otp, user.EmailVerificationOtpDigest)
	if err != nil {
		return err
	}

	if !otpOk {
		logger.DebugContext(ctx, ErrInvalidOTP.Error(), "user_id", user.ID, "otp", otp)

		if err := userRepo.IncrementEmailVerificationAttempts(ctx, user.ID); err != nil {
			return err
		}

		return ErrInvalidOTP
	}

	if user.EmailVerifiedAt.Valid {
		logger.DebugContext(ctx, ErrEmailAlreadyVerified.Error(), "user_id", user.ID)

		return ErrEmailAlreadyVerified
	}

	return userRepo.CompleteEmailVerification(ctx, user.ID)
}
