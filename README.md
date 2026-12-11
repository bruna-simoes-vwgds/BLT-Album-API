# BLT-Album-API

API for managing songs and albums. Uses the gin framework to serve requests, as well as mongoDB to store data.

## Running instructions

The project is dependent on environment variables. Before the program starts, an `.env` file should be created to load the environment variables into the program.

example .env file structure:
```
MONGO_URI=mongodb://localhost:27017/public?directConnection=true

ALBUM_COLLECTION_NAME=albums
SONG_COLLECTION_NAME=songs

GO_LISTENING_PORT=8081
GO_EXPOSE_PORT=8082
```

In this case, we set MONGO_URI as the IT DB so that the user can view some data in it. Deleting elements in the API using this DB 
will make the tests fail, so be careful. I recommend loading the dump within `./init` directory in the local db.

Using `mongodb://mongodb:27017/public?directConnection=true` in the .env file (along with the other variables), we can start our application
as simply as running:

```
docker compose up -d
```

## Endpoints

### Album endpoints (`v1/`)
 - **GET** `/albums`
 - **GET** `/album/id/:id`
 - **POST** `/album`
 - **DELETE** `/album/id/:id`

### Song endpoints
 - **GET** `/songs`
 - **GET** `/album/id/:id/songs`
 - **GET** `/song/:id`
 - **POST** `/song`
 - **DELETE** `/song/:id`

### Healthcheck
- GET `/health`

## Structures

### Song structure
 - songID:          string
 - songName:        string
 - artistName:      string
 - dateLaunched:    date
 - dateAltered:     date
 - songLength:      timestamp
 - Album:           Album

### Album structure
 - albumID:         string
 - albumName:       string
 - artistName:      string
 - dateLaunched:    date
 - dateAltered:     date
 - songs:           []Song

## IT tests:

You need to generate fakes for tests to pass, since repositories are mocked in order to test database failures:

```
go generate ./... 
```

You should see the `fake_` files in the `./testing/fakes` directory.

Upon running the IT tests, a coverage of 89.1% was reached:
![coverage_report.png](coverage_report.png)

> This coverage excludes all elements within the `./testing` directory, which denote testing elements only, and should not be tested themselves.