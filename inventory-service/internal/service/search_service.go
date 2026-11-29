package service

import (
	"booking-platform/inventory-service/internal/cache"
	"booking-platform/inventory-service/internal/dto"
	"booking-platform/inventory-service/internal/model"
	"booking-platform/inventory-service/internal/repository"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"math"
	"time"
)

type SearchService interface {
	SearchFlights(ctx context.Context, filter dto.FlightSearchFilter) (*dto.SearchResponse[model.Flight], error)
	SearchHotels(ctx context.Context, filter dto.HotelSearchFilter) (*dto.SearchResponse[dto.HotelSearchItem], error)
}

type searchService struct {
	repo  repository.InventoryRepository
	cache *cache.RedisCache
}

func NewSearchService(repo repository.InventoryRepository, redisCache *cache.RedisCache) SearchService {
	return &searchService{
		repo:  repo,
		cache: redisCache,
	}
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func buildCacheKey(prefix string, payload any) string {
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return prefix + ":" + hex.EncodeToString(sum[:])
}

func (s *searchService) SearchFlights(ctx context.Context, filter dto.FlightSearchFilter) (*dto.SearchResponse[model.Flight], error) {
	filter.Page, filter.PageSize = normalizePagination(filter.Page, filter.PageSize)
	cacheKey := buildCacheKey("search:flights", filter)

	reqCtx, cancel := context.WithTimeout(ctx, 350*time.Millisecond)
	defer cancel()

	var cached dto.SearchResponse[model.Flight]
	if s.cache != nil {
		hit, err := s.cache.GetJSON(reqCtx, cacheKey, &cached)
		if err != nil {
			log.Printf("redis get warning (flights): %v", err)
		} else if hit {
			cached.CacheHit = true
			return &cached, nil
		}
	}

	flights, total, err := s.repo.SearchFlights(reqCtx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.PageSize)))
	resp := &dto.SearchResponse[model.Flight]{
		Items: flights,
		Pagination: dto.PaginationMeta{
			Page:       filter.Page,
			PageSize:   filter.PageSize,
			TotalItems: total,
			TotalPages: totalPages,
		},
		CacheHit: false,
	}

	if s.cache != nil {
		if err := s.cache.SetJSON(reqCtx, cacheKey, resp); err != nil {
			log.Printf("redis set warning (flights): %v", err)
		}
	}

	return resp, nil
}

func (s *searchService) SearchHotels(ctx context.Context, filter dto.HotelSearchFilter) (*dto.SearchResponse[dto.HotelSearchItem], error) {
	filter.Page, filter.PageSize = normalizePagination(filter.Page, filter.PageSize)
	cacheKey := buildCacheKey("search:hotels", filter)

	reqCtx, cancel := context.WithTimeout(ctx, 350*time.Millisecond)
	defer cancel()

	var cached dto.SearchResponse[dto.HotelSearchItem]
	if s.cache != nil {
		hit, err := s.cache.GetJSON(reqCtx, cacheKey, &cached)
		if err != nil {
			log.Printf("redis get warning (hotels): %v", err)
		} else if hit {
			cached.CacheHit = true
			return &cached, nil
		}
	}

	items, total, err := s.repo.SearchHotels(reqCtx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.PageSize)))
	resp := &dto.SearchResponse[dto.HotelSearchItem]{
		Items: items,
		Pagination: dto.PaginationMeta{
			Page:       filter.Page,
			PageSize:   filter.PageSize,
			TotalItems: total,
			TotalPages: totalPages,
		},
		CacheHit: false,
	}

	if s.cache != nil {
		if err := s.cache.SetJSON(reqCtx, cacheKey, resp); err != nil {
			log.Printf("redis set warning (hotels): %v", err)
		}
	}

	return resp, nil
}