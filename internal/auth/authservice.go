package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
    "time"
	"ECommerce_APP/internal/user"

	"golang.org/x/crypto/bcrypt"
)

type Repository interface {
	Create(ctx context.Context, u user.User) (user.User, error)
	ByEmail(ctx context.Context, email string) (user.User, error)
	ByID(ctx context.Context, id string) (user.User, error)
}

type Service struct {
	repo         Repository
	tokenManager *TokenManager
	refreshRepo  RefreshTokenRepository
}

func NewService(userrepo Repository, tokenManager *TokenManager, refreshRepo RefreshTokenRepository) *Service {
	return &Service{
		repo: userrepo, 
		tokenManager: tokenManager,
		refreshRepo: refreshRepo,
	}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (user.User, error) {
	if err := validateRegisterRequest(req); err != nil {
		return user.User{}, err
	}

	_, err := s.repo.ByEmail(ctx, req.Email)
	if err == nil {
		return user.User{}, ErrEmailTaken
	}
	if !errors.Is(err, user.ErrNotFound) {
		return user.User{}, fmt.Errorf("check registered email: %w", err)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return user.User{}, fmt.Errorf("hash password: %w", err)
	}

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return user.User{}, fmt.Errorf("generate user id: %w", err)
	}

	created, err := s.repo.Create(ctx, user.User{
		ID:           hex.EncodeToString(idBytes),
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(passwordHash),
		Role:         user.RoleCustomer,
	})
	if err != nil {
		return user.User{}, fmt.Errorf("create user: %w", err)
	}
	return created, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (TokenPair, error) {
	if err := validateLoginRequest(req); err != nil {
		return TokenPair{}, err
	}
    // 1. Find user.
	u, err := s.repo.ByEmail(ctx, req.Email)
	if errors.Is(err, user.ErrNotFound) {
		return TokenPair{}, ErrInvalidCredentials
	}
	if err != nil {
		return TokenPair{}, fmt.Errorf("find user by email: %w", err)
	}
     // 2. Verify password.
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) || errors.Is(err, bcrypt.ErrHashTooShort) {
			return TokenPair{}, ErrInvalidCredentials
		}
		return TokenPair{}, fmt.Errorf("compare password hash: %w", err)
	}
     // 3. Generate access token.
	accessToken, err := s.tokenManager.GenerateAccessToken(u)
	log.Println("HEy the JWT token for USER Email:", u.Email, "JWT TOKEN --->", accessToken)
	if err != nil {
		return TokenPair{}, fmt.Errorf("generate access token: %w", err)
	}
    
	  // 4. Generate a session family ID.
    familyID, err := generateFamilyID()

    if err != nil {
        return TokenPair{}, err
    }

    // 5. Generate refresh token.
    rawRefreshToken, record, err := createRefreshTokenRecord(
        u.ID,
        familyID,
    )

    if err != nil {
        return TokenPair{}, err
    }

	 // 6. Save only the hash.
    if err := s.refreshRepo.Create(ctx, record); err != nil {
        return TokenPair{}, fmt.Errorf(
            "save refresh token: %w", err,
        )
    }

    // 7. Return both tokens.
    return TokenPair{
        AccessToken:  accessToken,
        RefreshToken: rawRefreshToken,
        TokenType:    "Bearer",
        ExpiresIn:    int64((15 * time.Minute).Seconds()),
    }, nil
}

// refersh token 
const refreshTokenLifetime = 7 * 24 * time.Hour

func createRefreshTokenRecord(userID string, familyID string,) (string, RefreshToken, error) {

    rawToken, err := GenerateRefreshToken()
    if err != nil {
        return "", RefreshToken{}, err
    }

    record := RefreshToken{
        TokenHash: HashRefreshToken(rawToken),
        UserID:    userID,
        FamilyID:  familyID,
        ExpiresAt: time.Now().UTC().Add(refreshTokenLifetime),
    }

    return rawToken, record, nil
}

func generateFamilyID() (string, error) {
    bytes := make([]byte, 16)

    if _, err := rand.Read(bytes); err != nil {
        return "", err
    }

    return hex.EncodeToString(bytes), nil
}


// Refersh function to return the new Access token and Refersh Token 
// when the Access token is expired and the Referesh token is valid


func (s *Service) Refresh(ctx context.Context,rawRefreshToken string,) (TokenPair, error) {

    // 1. Hash the incoming refresh token.
    oldHash := HashRefreshToken(rawRefreshToken)

    // 2. Find the existing refresh-token record.
    oldRecord, err := s.refreshRepo.ByHash(ctx, oldHash)

    if err != nil {
        return TokenPair{}, ErrInvalidRefreshToken
    }

    // 3. Detect expired tokens.
    if !time.Now().UTC().Before(oldRecord.ExpiresAt) {
        return TokenPair{}, ErrInvalidRefreshToken
    }

    // 4. Find the user associated with this session.
    u, err := s.repo.ByID(ctx, oldRecord.UserID)

    if err != nil {
        return TokenPair{}, ErrInvalidRefreshToken
    }

    // 5. Generate a new access token.
    accessToken, err := s.tokenManager.GenerateAccessToken(u)

    if err != nil {
        return TokenPair{}, fmt.Errorf(
            "generate access token: %w", err,
        )
    }

    // 6. Generate a replacement refresh token.
    newRawToken, newRecord, err := createRefreshTokenRecord(
        oldRecord.UserID,
        oldRecord.FamilyID,
    )

    if err != nil {
        return TokenPair{}, err
    }

    // 7. Atomically consume old token and save new token.
    err = s.refreshRepo.Rotate(
        ctx,
        oldHash,
        newRecord,
        time.Now().UTC(),
    )

    if err != nil {
        return TokenPair{}, err
    }

    // 8. Return the new token pair.
    return TokenPair{
        AccessToken:  accessToken,
        RefreshToken: newRawToken,
        TokenType:    "Bearer",
        ExpiresIn:    int64((15 * time.Minute).Seconds()),
    }, nil
}


//  Logout function to revoke the refresh token 

func (s *Service) Logout(ctx context.Context,rawRefreshToken string,) error {

    if rawRefreshToken == "" {
        return ErrInvalidRefreshToken
    }

    tokenHash := HashRefreshToken(rawRefreshToken)

    return s.refreshRepo.Revoke(ctx, tokenHash)
}