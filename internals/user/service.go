package user

import (
	"context"
	"time"
	"uuid"

	"golang.org/x/crypto/bcrypt"
)

type Repository interface {
	ByUsername(ctx context.Context, username string) (User, error)
	UsernameExists(ctx context.Context, username string) (bool, error)
	EmailExists(ctx context.Context, username string) (bool, error)
	Create(ctx context.Context, u User) error
	Delete(ctx context.Context, username string) error
	Update(ctx context.Context, id string, payload UpdateRequest) error
}

type Service struct {
	repo Repository
}

func NewSerivce(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Get(ctx context.Context, username string) (User, error) {
	user, err := s.repo.ByUsername(ctx, username)
	if err != nil {
		return User{}, err
	}

	return user, nil
}

func (s *Service) Create(ctx context.Context, payload CreateNewUserRquest) (User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	newUser := User{
		ID:        uuid.New().String(),
		Name:      payload.Name,
		Username:  payload.Username,
		Email:     payload.Email,
		Password:  string(hash),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	isValidInput := validateUser(CreateNewUserRquest{
		Name:     payload.Name,
		Username: payload.Username,
		Email:    payload.Email,
		Password: payload.Password,
	})
	if isValidInput != nil {
		return User{}, isValidInput
	}

	isUsernameUnique, err := s.repo.UsernameExists(ctx, payload.Username)
	if err != nil {
		return User{}, err
	}

	if isUsernameUnique {
		return User{}, ErrUsernameIsNotUnique
	}

	isEmailUnique, err := s.repo.UsernameExists(ctx, payload.Email)
	if err != nil {
		return User{}, err
	}
	if isEmailUnique {
		return User{}, ErrEmailIsNotUnique
	}

	err = s.repo.Create(ctx, newUser)
	if err != nil {
		return User{}, err
	}

	return newUser, nil
}

func (s *Service) Delete(ctx context.Context, username string) (User, error) {
	user, err := s.repo.ByUsername(ctx, username)
	if err != nil {
		return User{}, err
	}

	err = s.repo.Delete(ctx, user.Username)
	if err != nil {
		return User{}, err
	}

	return user, nil
}

func (s *Service) Update(
	ctx context.Context,
	payload UpdateRequest,
) (UpdateRequest, error) {

	user, err := s.repo.ByUsername(ctx, payload.Username)
	if err != nil {
		return UpdateRequest{}, err
	}
	// isUsernameUnique, err := s.repo.UsernameExists(ctx, user.Username)
	// if err != nil {
	// 	return UpdateRequest{}, nil
	// }
	//
	// if !isUsernameUnique {
	// 	return UpdateRequest{}, ErrUsernameIsNotUnique
	// }
	// isEmailUnique, err := s.repo.EmailExists(ctx, user.Email)
	// if err != nil {
	// 	return UpdateRequest{}, err
	// }
	//
	// if !isEmailUnique {
	// 	return UpdateRequest{}, err
	// }

	err = s.repo.Update(ctx, user.ID, payload)
	if err != nil {
		return UpdateRequest{}, err
	}

	return payload, nil
}
