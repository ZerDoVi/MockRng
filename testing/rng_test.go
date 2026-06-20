package testing

import (
	"context"
	"rng/randomchance"
	"testing"

	"github.com/pashagolub/pgxmock/v5"
)

type ArgStruct struct {
	answer    string
	coincided *bool
}

func (a ArgStruct) Match(v any) bool {
	str, ok := v.(string)
	if ok && str == a.answer {
		*a.coincided = true
		return true
	}
	return false
}

func TestRng(t *testing.T) {

	mockDB, err := pgxmock.NewConn(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("create mock failed %v", err)
	}

	defer mockDB.Close(context.Background())

	randomchance.DbRng = mockDB
	var correctC bool
	var incorrectC bool

	exec1 := mockDB.ExpectExec("INSERT INTO attempts(correct) VALUES ($1)").
		WithArgs(ArgStruct{answer: "correct", coincided: &correctC}).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	exec1.Maybe()

	exec2 := mockDB.ExpectExec("INSERT INTO attempts(incorrect) VALUES ($1)").
		WithArgs(ArgStruct{answer: "incorrect", coincided: &incorrectC}).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	exec2.Maybe()

	randomchance.Rng()
	if !correctC && !incorrectC {
		t.Error("two incorrect options arrived")
	}
	if correctC && incorrectC {
		t.Error("two correct options arrived")
	}
	if err := mockDB.ExpectationsWereMet(); err != nil {
		t.Errorf("request error - ")
	}
}
