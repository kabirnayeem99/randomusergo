package model

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
)

var firstNames = []string{"Rahim", "Karim", "Nayeem", "Hasan", "Imran"}
var lastNames = []string{"Ahmed", "Khan", "Uddin", "Hossain", "Ali"}
var streets = []string{"Main Road", "Lake View", "Station Road", "College Road"}

func GenerateMockUsers(n int) []User {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	users := make([]User, 0, n)

	for i := 0; i < n; i++ {
		fn := firstNames[r.Intn(len(firstNames))]
		ln := lastNames[r.Intn(len(lastNames))]

		name := fmt.Sprintf("%s %s", fn, ln)
		email := strings.ToLower(fmt.Sprintf("%s.%s%d@example.com",
			fn, ln, r.Intn(1000),
		))

		address := fmt.Sprintf("%d %s",
			r.Intn(200)+1,
			streets[r.Intn(len(streets))],
		)

		users = append(users, User{
			ID:      uuid.NewString(),
			Name:    name,
			Email:   email,
			Address: address,
		})
	}

	return users
}
