package watchlistItems

import (
	"context"
	"time"
	"uuid"

	"github.com/proAbenezer/anilog/internals/anime"
)

type Repository interface {
	ByID(ctx context.Context, id string) (WatchlistItems, error)
	Create(
		ctx context.Context,
		payload WatchlistItems,
	) error
	AddAnime(
		ctx context.Context,
		w WatchlistItems,
	) error
	Delete(ctx context.Context, animeID string) error
	DeleteAnime(ctx context.Context, id string, animeID string) error
	GetAnime(
		ctx context.Context,
		animeID string,
	) (anime.Anime, error)

	GetAnimes(
		ctx context.Context,
		wathclistID string,
	) ([]anime.Anime, error)
}

type Service struct {
	repo Repository
}

func NewSerivce(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ByID(ctx context.Context, id string) (WatchlistItems, error) {
	watchlist, err := s.repo.ByID(ctx, id)
	if err != nil {
		return WatchlistItems{}, err
	}

	return watchlist, nil
}

func (s *Service) GetWatchlistAnimes(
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
	payload CreateWatchlisItemstRequest,
) (WatchlistItems, error) {

	newWatchlistItems := WatchlistItems{
		ID:          uuid.New().String(),
		AnimeID:     payload.AnimeID,
		WatchlistID: payload.WatchlistID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	err := s.repo.Create(ctx, newWatchlistItems)
	if err != nil {
		return WatchlistItems{}, err
	}

	return newWatchlistItems, nil
}

func (s *Service) AddToWatchList(
	ctx context.Context,
	payload []AddToWatchlistRequest,
) ([]string, error) {
	var titles []string
	for _, p := range payload {

		newWatchlistItems := WatchlistItems{
			ID:          uuid.New().String(),
			AnimeID:     p.AnimeID,
			WatchlistID: p.WatchlistID,
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}

		err := s.repo.AddAnime(ctx, newWatchlistItems)
		if err != nil {
			return []string{}, err
		}

		anime, err := s.repo.GetAnime(ctx, p.AnimeID)
		if err != nil {
			return []string{}, err
		}
		titles = append(titles, anime.Title)
	}

	return titles, nil

}

func (s *Service) Delete(
	ctx context.Context,
	wathclistID string,
) error {
	err := s.repo.Delete(ctx, wathclistID)
	if err != nil {
		return err
	}
	return nil
}
func (s *Service) RemoveAnimeFromWatchlist(
	ctx context.Context,
	payload []DeleteAnimeRequest,
	id string,
) ([]string, error) {
	var titles []string
	for _, d := range payload {
		err := s.repo.DeleteAnime(ctx, id, d.AnimeID)
		if err != nil {
			return nil, err
		}

		anime, err := s.repo.GetAnime(ctx, d.AnimeID)
		if err != nil {
			return nil, err
		}

		titles = append(titles, anime.Title)
	}
	return titles, nil
}
