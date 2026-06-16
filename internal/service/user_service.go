package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	db "anyx/db/sqlc"
	"anyx/internal/models"
	"anyx/internal/repository"
)

const dateLayout = "2006-01-02"

var (
	ErrNotFound   = errors.New("user not found")
	ErrInvalidDOB = errors.New("dob must be a valid date in YYYY-MM-DD format")
	ErrFutureDOB  = errors.New("dob cannot be in the future")
)

type UserService struct {
	repo *repository.UserRepository
	now  func() time.Time
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
		now:  time.Now,
	}
}

func (s *UserService) Create(ctx context.Context, req models.UserRequest) (models.UserResponse, error) {
	dob, err := s.parseDOB(req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Create(ctx, db.CreateUserParams{
		Name: strings.TrimSpace(req.Name),
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *UserService) GetByID(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.UserWithAgeResponse{}, ErrNotFound
	}
	if err != nil {
		return models.UserWithAgeResponse{}, err
	}

	return toUserWithAgeResponse(user, s.now()), nil
}

func (s *UserService) List(ctx context.Context) ([]models.UserWithAgeResponse, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]models.UserWithAgeResponse, 0, len(users))
	now := s.now()
	for _, user := range users {
		responses = append(responses, toUserWithAgeResponse(user, now))
	}
	return responses, nil
}

func (s *UserService) Update(ctx context.Context, id int32, req models.UserRequest) (models.UserResponse, error) {
	dob, err := s.parseDOB(req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Update(ctx, db.UpdateUserParams{
		ID:   id,
		Name: strings.TrimSpace(req.Name),
		Dob:  dob,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return models.UserResponse{}, ErrNotFound
	}
	if err != nil {
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *UserService) Delete(ctx context.Context, id int32) error {
	if _, err := s.repo.GetByID(ctx, id); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}

func CalculateAge(dob, now time.Time) int {
	age := now.Year() - dob.Year()
	birthdayThisYear := time.Date(now.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, now.Location())
	if now.Before(birthdayThisYear) {
		age--
	}
	return age
}

func (s *UserService) parseDOB(raw string) (time.Time, error) {
	dob, err := time.Parse(dateLayout, raw)
	if err != nil {
		return time.Time{}, ErrInvalidDOB
	}

	today := s.now()
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	if dob.After(todayDate) {
		return time.Time{}, ErrFutureDOB
	}

	return dob, nil
}

func toUserResponse(user db.User) models.UserResponse {
	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format(dateLayout),
	}
}

func toUserWithAgeResponse(user db.User, now time.Time) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format(dateLayout),
		Age:  CalculateAge(user.Dob, now),
	}
}
