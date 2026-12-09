package service

import (
	"context"
	"errors"
	"fmt"

	"study-api/internal/dto"
	"study-api/internal/models"
	"study-api/internal/repository"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidID     = errors.New("invalid id")
	ErrUserNotFound  = errors.New("user not found")
	ErrEmailTaken    = errors.New("email already exists")
	ErrUserNameTaken = errors.New("username already exists")
)

type UserService struct {
	Repo *repository.UserRepository
}

func (s *UserService) List(ctx context.Context) ([]models.User, error) {
	return s.Repo.FindAll(ctx)
}

func (s *UserService) Get(ctx context.Context, id string) (*models.User, error) {
	oid, err := parseID(id)
	if err != nil {
		return nil, err
	}
	return mapNotFound(s.Repo.FindByID(ctx, oid))
}

func (s *UserService) Create(ctx context.Context, req dto.CreateUserRequest) (*models.User, error) {
	existing, err := s.Repo.FindByEmailOrUserName(ctx, req.Email, req.User)
	switch {
	case err == nil && existing.Email == req.Email:
		return nil, ErrEmailTaken
	case err == nil:
		return nil, ErrUserNameTaken
	case !errors.Is(err, repository.ErrNotFound):
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		UserName: req.User,
		Email:    req.Email,
		Password: string(hashed),
		Name:     req.Name,
		Age:      req.Age,
	}
	if err := s.Repo.Insert(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Update(ctx context.Context, id string, req dto.UpdateUserRequest) (*models.User, error) {
	oid, err := parseID(id)
	if err != nil {
		return nil, err
	}

	fields := bson.M{}
	if req.Name != nil {
		fields["name"] = *req.Name
	}
	if req.Age != nil {
		fields["age"] = *req.Age
	}

	return mapNotFound(s.Repo.Update(ctx, oid, fields))
}

func (s *UserService) Delete(ctx context.Context, id string) error {
	oid, err := parseID(id)
	if err != nil {
		return err
	}

	err = s.Repo.Delete(ctx, oid)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrUserNotFound
	}
	return err
}

func (s *UserService) ChangePermission(ctx context.Context, req dto.ChangePermissionRequest) error {
	fmt.Println(req.ID)

	oid, err := parseID(req.ID)
	if err != nil {
		return err
	}

	changed, err := s.Repo.ChangePermission(ctx, oid, req.Role)
	if changed != true {
		return err
	}

	return nil
}

func parseID(id string) (primitive.ObjectID, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return primitive.NilObjectID, ErrInvalidID
	}
	return oid, nil
}

func mapNotFound(user *models.User, err error) (*models.User, error) {
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrUserNotFound
	}
	return user, err
}
