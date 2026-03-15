package providers

import (
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/commands"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/listeners"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/queries"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/services"
	bookmongo "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/infrastructures/mongo"
	bookpostgres "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/infrastructures/postgres"
	bookredis "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/infrastructures/redis"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/presentation/controllers"
	"github.com/kev1nandreas/go-rest-api-template/shared/cache"
	"gorm.io/gorm"
)

type ModuleDependencies struct {
	Controller *controllers.Controller
}

func NewModuleDependencies(db *gorm.DB, cacheClient cache.Cache) ModuleDependencies {
	repo := bookpostgres.NewBookRepository(db)
	listCache := bookredis.NewBookListCache(cacheClient)
	auditLogger := bookmongo.NewBookActivityLogRepository()
	dispatcher := listeners.NewDispatcher(
		listeners.NewCacheInvalidationListener(listCache),
		listeners.NewActivityLogListener(auditLogger),
	)

	service := services.New(services.Dependencies{
		ListBooks:  queries.NewListBooksHandler(repo, listCache),
		FindBook:   queries.NewFindBookHandler(repo),
		CreateBook: commands.NewCreateBookHandler(repo),
		UpdateBook: commands.NewUpdateBookHandler(repo),
		DeleteBook: commands.NewDeleteBookHandler(repo),
		Dispatcher: dispatcher,
	})

	return ModuleDependencies{Controller: controllers.New(service)}
}
