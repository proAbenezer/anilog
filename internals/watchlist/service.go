package watchlist

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/proAbenezer/anilog/internals/anime"
	"github.com/proAbenezer/anilog/internals/utils"
)

type Repository interface {
	ByID(ctx context.Context, id string) (Watchlist, error)
	Create(
		ctx context.Context,
		payload Watchlist,
	) error
	Delete(ctx context.Context, title string) error
	Update(ctx context.Context,
		title string,
		payload UpdateWatchlistRequest,
	) error
	GetAnime(
		ctx context.Context,
		id string,
	) (anime.Anime, error)
}

type Service struct {
	repo Repository
}

func NewSerivce(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ByID(ctx context.Context, id string) (Watchlist, error) {
	watchlist, err := s.repo.ByID(ctx, id)
	if err != nil {
		return Watchlist{}, err
	}

	return watchlist, nil
}

func (s *Service) Create(
	ctx context.Context,
	payload CreateWatchlistRequest,
) (Watchlist, error) {

	startedAt, err := utils.ParseDate(payload.StartedAt)
	if err != nil {
		return Watchlist{}, err
	}
	completedAt, err := utils.ParseDate(payload.CompletedAt)
	if err != nil {
		return Watchlist{}, err
	}
	newWatchlist := Watchlist{
		ID:              uuid.New().String(),
		UserID:          payload.UserID,
		AnimeID:         payload.AnimeID,
		EpisodesWatched: payload.EpisodesWatched,
		Status:          payload.Status,
		Score:           payload.Score,
		StartedAt:       startedAt,
		CompletedAt:     completedAt,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}

	fmt.Printf("ID: %s, UserId: %s, Anime: %s", newWatchlist.ID, newWatchlist.UserID, newWatchlist.AnimeID)
	err := s.repo.Create(ctx, newWatchlist)
	if err != nil {
		return Watchlist{}, err
	}

	return newWatchlist, nil
}

func (s *Service) Delete(ctx context.Context, id string) (string, error) {
	watchlist, err := s.repo.ByID(ctx, id)
	if err != nil {
		return "", err
	}

	err = s.repo.Delete(ctx, watchlist.ID)
	if err != nil {
		return "", err
	}
	anime, err := s.repo.GetAnime(ctx, watchlist.ID)
	if err != nil {
		return "", err
	}
	return anime.Title, nil
}

func (s *Service) Update(
	ctx context.Context,
	id string,
	payload UpdateWatchlistRequest,
) (Watchlist, error) {

	watchlist, err := s.repo.ByID(ctx, id)
	if err != nil {
		return Watchlist{}, err
	}

	err = s.repo.Update(ctx, watchlist.ID, payload)
	if err != nil {
		return Watchlist{}, err
	}

	return watchlist, nil
}
