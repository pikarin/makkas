package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestUsersAreStoredInTheDatabase(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)

	client.AssertDatabaseHas("users", db.Values{
		"id":    user.ID,
		"email": user.Email,
	})
}
