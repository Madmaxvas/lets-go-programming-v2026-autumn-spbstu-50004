package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/Madmaxvas/task-6/internal/db"
)

var errExpected = errors.New("expected error")

type rowTestDB struct {
	names       []string
	errExpected error
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testTable := []rowTestDB{
		{
			names:       []string{"Ivan", "Gena228"},
			errExpected: nil,
		},
		{
			names:       nil,
			errExpected: errExpected,
		},
	}

	for idx, row := range testTable {
		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err, "unexpected error creating sqlmock")

		dbService := db.New(mockDB)

		mock.ExpectQuery("SELECT name FROM users").
			WillReturnRows(mockDBRows(row.names)).
			WillReturnError(row.errExpected)

		names, err := dbService.GetNames()

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d", idx)
			require.Nil(t, names, "row: %d, names must be nil", idx)

			continue
		}

		require.NoError(t, err, "row: %d", idx)
		require.Equal(t, row.names, names, "row: %d", idx)
	}
}

func mockDBRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})

	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}
