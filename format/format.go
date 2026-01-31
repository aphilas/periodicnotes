package format

import (
	"strconv"
	"time"

	"github.com/lestrrat-go/strftime"
)

var formatter *strftime.Strftime

func init() {
	quarterAppender := strftime.AppendFunc(func(b []byte, t time.Time) []byte {
		quarter := (int(t.Month())-1)/3 + 1
		return append(b, strconv.Itoa(quarter)...)
	})

	formatter, _ = strftime.New("",
		strftime.WithSpecification('Q', quarterAppender),
	)
}

func Format(pattern string, t time.Time) string {
	quarterAppender := strftime.AppendFunc(func(b []byte, t time.Time) []byte {
		quarter := (int(t.Month())-1)/3 + 1
		return append(b, strconv.Itoa(quarter)...)
	})

	f, err := strftime.New(pattern,
		strftime.WithSpecification('Q', quarterAppender),
	)
	if err != nil {
		return pattern
	}

	return f.FormatString(t)
}
