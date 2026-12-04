package user

import (
	"context"
	"uuid"
	"golang.org/x/crypto/bcrypt"
)

type Repository interface {
	ByID(ctx context.Context, id string)(User, error)
	Create(ctx context.Context, u User) error 

}

type Service struct{
	repo Repository 
}

func NewSerivce(repo Repository) *Service{
	return &Service{repo: repo}
}

func(s *Service) Get(ctx context.Context, id string)(User,error){
	user, err := s.repo.ByID(ctx, id)
	if err != nil{
		return User{}, err
	}

	return user, nil
}


func(s *Service) Create(ctx context.Context, payload CreateNewUserRquest)(User,error){
	hash, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)

	if err != nil {
		return User{}, err
	}
	newUser := User{
		ID: uuid.New().String(),
		Name: payload.Name,
		Username: payload.Username,
		Email: payload.Email,
		Password: string(hash),
	}

	isValidInput := validateUser(CreateNewUserRquest{		
		Name: payload.Name,
		Username: payload.Username,
		Email: payload.Email,
		Password: payload.Password,

	})
	if isValidInput != nil{
		return User{}, isValidInput
	}

	err = s.repo.Create(ctx, newUser)
	if err != nil{
		return User{}, err
	}

	return newUser, nil 
}
