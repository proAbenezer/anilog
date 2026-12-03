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
	if payload.Name == ""{
		return User{}, ErrNameRequired
	}

	if payload.Username == ""{
		return User{}, ErrUsernameRequired 
	}
	if payload.Password == ""{
		return User{}, ErrPasswordRequired 
	}
	if payload.Email == "" {
		return User{}, ErrEmailRequired 
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	newUser := User{
		ID: uuid.New().String(),
		Name: payload.Name,
		Username: payload.Username,
		Password: string(hash),
	}

	err = s.repo.Create(ctx, newUser)
	if err != nil{
		return User{}, err
	}

	return newUser, nil 
}
