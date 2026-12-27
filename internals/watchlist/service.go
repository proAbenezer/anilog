package watchlist

import (
	"context"
	"time"
	"uuid"

	"github.com/proAbenezer/anilog/internals/anime"
)

type Repository interface {
	ByID(ctx context.Context, id string) (Watchlist, error)
	GetAllWatchlist(ctx context.Context) ([]Watchlist, error)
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
	GetAnimes(
		ctx context.Context,
		id string,
	) ([]anime.Anime, error)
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

func (s *Service) GetAllWatchlist(ctx context.Context) ([]Watchlist, error) {
	watchlist, err := s.repo.GetAllWatchlist(ctx)
	if err != nil {
		return []Watchlist{}, err
	}
	return watchlist, nil
}

func (s *Service) GetAllAnime(
	ctx context.Context,
	id string,
) ([]anime.Anime, error) {
	animes, err := s.repo.GetAnimes(ctx, id)
	if err != nil {
		return []anime.Anime{}, err
	}
	return animes, nil
}

func (s *Service) Create(
	ctx context.Context,
	payload CreateWatchlistRequest,
) (Watchlist, error) {

	newWatchlist := Watchlist{
		ID:        uuid.New().String(),
		UserID:    payload.UserID,
		Name:      payload.Name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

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
	anime, err := s.repo.GetAnime(ctx, watchlist.ID)
	if err != nil {
		return "", err
	}
	err = s.repo.Delete(ctx, watchlist.ID)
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
