package db_test

import (
	"context"
	"testing"

	"github.com/goropikari/go_db_parallel_test/domain2/db"
	"github.com/goropikari/go_db_parallel_test/model"
	dummydb "github.com/goropikari/go_db_parallel_test/testing/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepository_Save(t *testing.T) {
	t.Run("Save/Get user", func(t *testing.T) {
		// arrange
		txdb := dummydb.NewDB(t, dsn)
		repo := db.NewUserRepository(txdb)
		user := &model.User{Name: "John Doe", Email: "foo@example.com"}

		// act 1
		id, err := repo.Save(context.Background(), user)

		// assert 1
		require.NoError(t, err)

		// act 2
		savedUser, err := repo.Get(context.Background(), id)

		// assert 2
		require.NoError(t, err)
		require.NotNil(t, savedUser)
		require.Equal(t, user.Name, savedUser.Name)
		require.Equal(t, user.Email, savedUser.Email)
	})

	t.Run("independent other subtest", func(t *testing.T) {
		// arrange
		txdb := dummydb.NewDB(t, dsn)
		repo := db.NewUserRepository(txdb)
		user := &model.User{Name: "John Doe", Email: "foo@example.com"}

		// act 1
		id, err := repo.Save(context.Background(), user)

		// assert 1
		require.NoError(t, err)

		// act 2
		savedUser, err := repo.Get(context.Background(), id)

		// assert 2
		require.NoError(t, err)
		require.NotNil(t, savedUser)
		require.Equal(t, user.Name, savedUser.Name)
		require.Equal(t, user.Email, savedUser.Email)
	})

	t.Run("dup email", func(t *testing.T) {
		// arrange
		txdb := dummydb.NewDB(t, dsn)
		repo := db.NewUserRepository(txdb)
		user := &model.User{Name: "John Doe", Email: "foo@example.com"}
		_, err := repo.Save(context.Background(), user)
		require.NoError(t, err)

		// act
		_, err = repo.Save(context.Background(), user)

		// assert
		require.Error(t, err)
		assert.ErrorContains(t, err, "Duplicate entry")
	})

	t.Run("update deadlock test", func(t *testing.T) {
		// arrange
		txdb := dummydb.NewDB(t, dsn)
		repo := db.NewUserRepository(txdb)
		_, err := repo.Save(context.Background(), &model.User{Name: "Alice", Email: "alice@example.com"})
		require.NoError(t, err)
		_, err = repo.Save(context.Background(), &model.User{Name: "Mike", Email: "mike@example.com"})
		require.NoError(t, err)

		// act 1
		err = repo.Update(context.Background(), "m-Mike", "mike@example.com")

		// assert 1
		require.NoError(t, err)

		// act 2
		err = repo.Update(context.Background(), "a-Alice", "alice@example.com")

		// assert 2
		require.NoError(t, err)
	})
}
