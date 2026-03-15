package redis

import (
	"context"
	"encoding/json"
	"time"

	redislib "github.com/go-redis/redis/v8"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/valueobjects"
	sharedcache "github.com/kev1nandreas/go-rest-api-template/shared/cache"
)

const listCachePattern = "books:*"

type cachedBookList struct {
	Total int64           `json:"total"`
	Books []entities.Book `json:"books"`
}

type BookListCache struct {
	client sharedcache.Cache
}

func NewBookListCache(client sharedcache.Cache) *BookListCache {
	return &BookListCache{client: client}
}

func (c *BookListCache) GetList(ctx context.Context, params valueobjects.BookListParams) ([]entities.Book, int64, bool, error) {
	if c == nil || c.client == nil {
		return nil, 0, false, nil
	}

	payload, err := c.client.Get(ctx, params.CacheKey()).Result()
	if err != nil {
		if err == redislib.Nil {
			return nil, 0, false, nil
		}

		return nil, 0, false, err
	}

	var cached cachedBookList
	if err := json.Unmarshal([]byte(payload), &cached); err != nil {
		return nil, 0, false, err
	}

	return cached.Books, cached.Total, true, nil
}

func (c *BookListCache) StoreList(ctx context.Context, params valueobjects.BookListParams, books []entities.Book, total int64) error {
	if c == nil || c.client == nil {
		return nil
	}

	payload, err := json.Marshal(cachedBookList{Total: total, Books: books})
	if err != nil {
		return err
	}

	return c.client.Set(ctx, params.CacheKey(), payload, 5*time.Minute).Err()
}

func (c *BookListCache) InvalidateList(ctx context.Context) error {
	if c == nil || c.client == nil {
		return nil
	}

	keys, err := c.client.Keys(ctx, listCachePattern).Result()
	if err != nil || len(keys) == 0 {
		return err
	}

	return c.client.Del(ctx, keys...).Err()
}
