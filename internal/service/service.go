package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertString(str string) string {
	str = strings.ToUpper(str)
	for _, v := range str {
		if v != '.' && v != '-' && v != ' ' {
			return morse.ToMorse(str)
		}
	}

	return morse.ToText(str)
}
