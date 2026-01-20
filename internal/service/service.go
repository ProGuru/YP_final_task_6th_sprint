// service. В этом пакете вам нужно будет реализовать функцию, которая будет автоматически определять, в каком виде (текст или код Морзе) вы получили данные из файла.
package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isTextIsMorseStr(s string) bool {
	f := func(r rune) bool {
		return r == '.' || r == '-'
	}
	return strings.ContainsFunc(s, f)
}

func MorseConvert(s string) (string, error) {
	if s == "" {
		return "", fmt.Errorf("для преобразования была отправлена пустая строка")
	}

	if isTextIsMorseStr(s) {
		return morse.ToText(s), nil
	} else {
		return morse.ToMorse(s), nil
	}
}
