package randomchance

import (
	"context"
	"log"
	"math/rand"

	"github.com/jackc/pgx/v5/pgconn"
)

type DbInterface interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

var DbRng DbInterface
var WinChance = 50

func Rng() {

	chance := rand.Intn(100)

	if WinChance > chance {

		att := "correct"

		_, err := DbRng.Exec(context.Background(), "INSERT INTO attempts(correct) VALUES ($1)", att)
		if err != nil {
			log.Printf("correct error - %v", err)
			return
		}
	} else {

		att := "incorrect"

		_, err := DbRng.Exec(context.Background(), "INSERT INTO attempts(incorrect) VALUES ($1)", att)
		if err != nil {
			log.Printf("incorrect error - %v", err)
			return
		}
	}

}
