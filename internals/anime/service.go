package anime

import (
	"context"
	"time"
	"uuid"
)

type Repository interface {
	ByID(ctx context.Context, id string) (GetAnimeRequest, error)
	ByTitle(ctx context.Context, title string) (GetAnimeRequest, error)
	Create(
		ctx context.Context,
		payload Anime,
	) error
	Delete(ctx context.Context, title string) error
	Update(ctx context.Context,
		title string,
		payload UpdateAnimeRequest,
	) error
}

type Service struct {
	repo Repository
}

func NewSerivce(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ByID(ctx context.Context, id string) (GetAnimeRequest, error) {
	anime, err := s.repo.ByID(ctx, id)
	if err != nil {
		return GetAnimeRequest{}, err
	}

	return anime, nil
}
func (s *Service) ByTitle(ctx context.Context, title string) (GetAnimeRequest, error) {
	anime, err := s.repo.ByTitle(ctx, title)
	if err != nil {
		return GetAnimeRequest{}, err
	}

	return anime, nil
}

func (s *Service) Create(
	ctx context.Context,
	payload CreateAnimeRequest,
) (Anime, error) {
	newAnime := Anime{
		ID:            uuid.New().String(),
		MALID:         payload.MALID,
		Title:         payload.Title,
		JapaneseTitle: payload.JapaneseTitle,
		Episodes:      payload.Episodes,
		Synopsis:      payload.Synopsis,
		Status:        payload.Status,
		Score:         payload.Score,
		Genres:        payload.Genres,
		ImagesURL:     payload.ImagesURL,
		Release:       payload.Release,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}
	err := s.repo.Create(ctx, newAnime)
	if err != nil {
		return Anime{}, err
	}

	return newAnime, nil
}

func (s *Service) Delete(ctx context.Context, id string) (string, error) {
	anime, err := s.repo.ByID(ctx, id)
	if err != nil {
		return "", err
	}

	err = s.repo.Delete(ctx, anime.ID)
	if err != nil {
		return "", err
	}

	return anime.Title, nil
}

func (s *Service) Update(
	ctx context.Context,
	payload UpdateAnimeRequest,
) (UpdateAnimeRequest, error) {

	anime, err := s.repo.ByTitle(ctx, payload.Title)
	if err != nil {
		return UpdateAnimeRequest{}, err
	}

	err = s.repo.Update(ctx, anime.ID, payload)
	if err != nil {
		return UpdateAnimeRequest{}, err
	}

	return payload, nil
}
