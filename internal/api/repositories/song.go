package repositories

import (
	"album-app/internal/api/models"

	"github.com/bytedance/gopkg/util/logger"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

//go:generate go tool counterfeiter -generate -o ./../../../testing/fakes

type SongRepository struct {
	RepositoryInterface SongRepoInterface
	db                  *mongo.Database
	collection          *mongo.Collection
}

func NewSongRepository(db *mongo.Database) *SongRepository {
	return &SongRepository{
		db:         db,
		collection: db.Collection("songs"),
	}
}

//counterfeiter:generate . SongRepoInterface
type SongRepoInterface interface {
	FindSongById(c *gin.Context, id string) (*models.Song, error)
	GetAllSongs(c *gin.Context) ([]models.Song, error)
	CreateSong(c *gin.Context, song models.Song) error
	DeleteSongById(c *gin.Context, id string) (bool, error)
}

func (repo *SongRepository) FindSongById(c *gin.Context, id string) (*models.Song, error) {
	cursor, err := repo.collection.Find(c, bson.M{"song_id": id})

	if err != nil {
		logger.Errorf("Error finding song by id in database: %v", err)
		return nil, err
	}

	var song []models.Song
	if err = cursor.All(c, &song); err != nil {
		logger.Errorf("Error iterating through song with id in database: %v", err)
		return nil, err
	}

	if len(song) == 0 {
		return nil, nil
	}

	return &song[0], nil
}

func (repo *SongRepository) GetAllSongs(c *gin.Context) ([]models.Song, error) {
	cursor, err := repo.collection.Find(c, bson.M{})

	if err != nil {
		logger.Error("Error finding song by id in database: ", err)
		return nil, err
	}

	var songs []models.Song
	if err = cursor.All(c, &songs); err != nil {
		logger.Error("Error iterating through song with id in database: ", err)
		return nil, err
	}

	return songs, nil
}

func (repo *SongRepository) CreateSong(c *gin.Context, song models.Song) error {
	_, err := repo.collection.InsertOne(c, song)

	if err != nil {
		return err
	}

	return nil
}

func (repo *SongRepository) DeleteSongById(c *gin.Context, id string) (bool, error) {
	deleteResult, err := repo.collection.DeleteOne(c, bson.M{"song_id": id})

	if err != nil {
		return false, err
	}

	return deleteResult.DeletedCount > 0, nil
}
