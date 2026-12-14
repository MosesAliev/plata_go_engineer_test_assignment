package repository

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"plata_go_engineer_test_assignment/internal/domain"
)

func newTestRepository(t *testing.T) (*PostgresRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		_ = db.Close()
	})
	return NewPostgresRepository(db), mock
}

func TestCreate(t *testing.T) {
	repo, mock := newTestRepository(t)
	q := domain.NewQuoteUpdate("", "EUR/MXN")
	mock.ExpectQuery(createQuote).WithArgs("EUR/MXN").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(42)))
	if id, err := repo.Create(t.Context(), q); id != "42" || err != nil {
		t.Fatalf("Create: got (%q, %v), want (42, nil)", id, err)
	}
	wantErr := errors.New("insert failed")
	mock.ExpectQuery(createQuote).WithArgs("EUR/MXN").WillReturnError(wantErr)
	if id, err := repo.Create(t.Context(), q); id != "" || !errors.Is(err, wantErr) {
		t.Fatalf("Create: got (%q, %v), want empty ID and insert error", id, err)
	}
}

func TestGetPending(t *testing.T) {
	repo, mock := newTestRepository(t)
	cols := []string{"id", "code"}
	mock.ExpectQuery(nextPending).WithoutArgs().WillReturnRows(sqlmock.NewRows(cols).AddRow(int64(42), "USD/EUR"))
	q, err := repo.GetPending(t.Context())
	if err != nil || q == nil || q.ID() != "42" || q.Code() != "USD/EUR" {
		t.Fatalf("GetPending: got (%+v, %v)", q, err)
	}
	dbErr := errors.New("select failed")
	mock.ExpectQuery(nextPending).WithoutArgs().WillReturnRows(sqlmock.NewRows(cols))
	mock.ExpectQuery(nextPending).WithoutArgs().WillReturnError(dbErr)
	for _, wantErr := range []error{sql.ErrNoRows, dbErr} {
		if q, err := repo.GetPending(t.Context()); q != nil || !errors.Is(err, wantErr) {
			t.Fatalf("GetPending: got (%+v, %v), want (nil, %v)", q, err, wantErr)
		}
	}
}

func TestUpdate(t *testing.T) {
	repo, mock := newTestRepository(t)
	date := time.Unix(1700000000, 0).UTC()
	q := domain.NewQuoteUpdate("42", "EUR/MXN")
	q.ApplyRate(17.25, date)
	mock.ExpectExec(updateQuote).WithArgs("42", 17.25, date).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.Update(t.Context(), q); err != nil {
		t.Fatal(err)
	}
	wantErr := errors.New("update failed")
	mock.ExpectExec(updateQuote).WithArgs("42", 17.25, date).WillReturnError(wantErr)
	if err := repo.Update(t.Context(), q); !errors.Is(err, wantErr) {
		t.Fatalf("Update: got %v, want %v", err, wantErr)
	}
}

func TestMarkFailed(t *testing.T) {
	repo, mock := newTestRepository(t)
	mock.ExpectExec(failQuote).WithArgs("42").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.MarkFailed(t.Context(), "42"); err != nil {
		t.Fatal(err)
	}
	wantErr := errors.New("status update failed")
	mock.ExpectExec(failQuote).WithArgs("42").WillReturnError(wantErr)
	if err := repo.MarkFailed(t.Context(), "42"); !errors.Is(err, wantErr) {
		t.Fatalf("MarkFailed: got %v, want %v", err, wantErr)
	}
}

func TestGetUpdateById(t *testing.T) {
	cols := []string{"status", "price", "updated_at"}
	date := time.Unix(1700000000, 0).In(time.FixedZone("UTC+3", 3*3600))
	dbErr := errors.New("select failed")
	for _, tc := range []struct {
		name string
		rows *sqlmock.Rows
		err  error
	}{
		{"ready", sqlmock.NewRows(cols).AddRow("ready", "17.2500000000", date), nil},
		{"pending", sqlmock.NewRows(cols).AddRow("pending", nil, nil), domain.ErrQuotePending},
		{"failed", sqlmock.NewRows(cols).AddRow("failed", nil, nil), domain.ErrQuoteFailed},
		{"not found", sqlmock.NewRows(cols), sql.ErrNoRows},
		{"database error", nil, dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, mock := newTestRepository(t)
			query := mock.ExpectQuery(getUpdateById).WithArgs("42")
			if tc.rows == nil {
				query.WillReturnError(dbErr)
			} else {
				query.WillReturnRows(tc.rows)
			}
			price, updatedAt, err := repo.GetUpdateById(t.Context(), domain.NewQuoteUpdate("42", ""))
			checkQuotation(t, price, updatedAt, err, 17.25, date.UTC(), tc.err)
		})
	}
}

func TestGetLastQuote(t *testing.T) {
	repo, mock := newTestRepository(t)
	cols := []string{"price", "updated_at"}
	date := time.Unix(1700000000, 0).In(time.FixedZone("UTC+3", 3*3600))
	dbErr := errors.New("select failed")
	mock.ExpectQuery(getLastQuote).WithArgs("EUR/MXN").WillReturnRows(sqlmock.NewRows(cols).AddRow("19.5000000000", date))
	mock.ExpectQuery(getLastQuote).WithArgs("EUR/MXN").WillReturnRows(sqlmock.NewRows(cols))
	mock.ExpectQuery(getLastQuote).WithArgs("EUR/MXN").WillReturnError(dbErr)
	for _, wantErr := range []error{nil, sql.ErrNoRows, dbErr} {
		price, updatedAt, err := repo.GetLastQuote(t.Context(), "EUR/MXN")
		checkQuotation(t, price, updatedAt, err, 19.5, date.UTC(), wantErr)
	}
}

func checkQuotation(t *testing.T, price float64, date time.Time, err error, wantPrice float64, wantDate time.Time, wantErr error) {
	t.Helper()
	if wantErr != nil {
		wantPrice, wantDate = 0, time.Time{}
	}
	if price != wantPrice || date != wantDate || !errors.Is(err, wantErr) {
		t.Fatalf("got (%v, %v, %v), want (%v, %v, %v)", price, date, err, wantPrice, wantDate, wantErr)
	}
}
