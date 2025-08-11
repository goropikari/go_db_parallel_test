package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/goropikari/go_db_parallel_test/domain1/db"
	"github.com/goropikari/go_db_parallel_test/domain1/model"
	dummydb "github.com/goropikari/go_db_parallel_test/testing/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepository_Save(t *testing.T) {
	fmt.Println()
	fmt.Println()
	fmt.Println(dsn)
	fmt.Println()
	fmt.Println()

	t.Run("Save/Get user", func(t *testing.T) {
		// arrange
		txdb := dummydb.NewTXDB(t, dsn)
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
		txdb := dummydb.NewTXDB(t, dsn)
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
		txdb := dummydb.NewTXDB(t, dsn)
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
}
